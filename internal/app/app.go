package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/config"
	categoryRepo "github.com/burbble/clip-search/internal/infrastructure/repository/category"
	eventRepo "github.com/burbble/clip-search/internal/infrastructure/repository/event"
	userRepo "github.com/burbble/clip-search/internal/infrastructure/repository/user"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	httpRouter "github.com/burbble/clip-search/internal/interfaces/http"
	analyticsHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/analytics"
	authHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/auth"
	eventHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/event"
	recommendationHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/recommendation"
	searchHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/search"
	videoHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/video"
	"github.com/burbble/clip-search/internal/interfaces/http/middleware"
	analyticsService "github.com/burbble/clip-search/internal/service/analytics"
	authService "github.com/burbble/clip-search/internal/service/auth"
	categoryService "github.com/burbble/clip-search/internal/service/category"
	eventService "github.com/burbble/clip-search/internal/service/event"
	recommendationService "github.com/burbble/clip-search/internal/service/recommendation"
	searchService "github.com/burbble/clip-search/internal/service/search"

	"github.com/burbble/clip-search/pkg/cache"
	"github.com/burbble/clip-search/pkg/jwt"
	"github.com/burbble/clip-search/pkg/logger"
	"github.com/burbble/clip-search/pkg/postgres"
)

type App struct {
	cfg         *config.Config
	httpServer  *http.Server
	engine      *gin.Engine
	connections []io.Closer
	logger      logger.Interface
	jwt         jwt.Interface
	cache       cache.Interface
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewApp(cfg *config.Config) (*App, error) {
	ctx, cancel := context.WithCancel(context.Background())
	log := logger.New(cfg.Log.Level)

	jwtService := jwt.New(cfg.JWT.SecretKey, cfg.JWT.TTL)

	redisCache, err := cache.NewRedis(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
		cfg.Redis.MaxRetries,
		cfg.Redis.PoolSize,
	)
	if err != nil {
		log.Fatal(fmt.Sprintf("app - NewApp - cache.NewRedis: %s", err.Error()))
	}
	log.Info(ctx, "Redis connection established")

	app := &App{
		cfg:         cfg,
		connections: make([]io.Closer, 0),
		logger:      log,
		jwt:         jwtService,
		cache:       redisCache,
		ctx:         ctx,
		cancel:      cancel,
	}

	pg, err := postgres.New(
		GetDbConnectionUrl(cfg),
		postgres.MinPoolSize(cfg.Database.PoolMinConnections),
		postgres.MaxPoolSize(cfg.Database.PoolMaxConnections),
		postgres.IdleTimeoutMinutes(time.Duration(cfg.Database.IdleTimeoutMinutes)),
	)
	if err != nil {
		log.Fatal(fmt.Sprintf("app - Run - postgres.New: %s", err.Error()))
	}

	err = pg.Pool.Ping(context.Background())
	if err != nil {
		log.Fatal(fmt.Sprintf("app - Run - postgres.Ping: %s", err.Error()))
	}
	app.logger.Info(ctx, "Database connection established")

	app.connections = append(app.connections, pg)
	app.connections = append(app.connections, redisCache)

	gin.SetMode(cfg.App.Mode)

	validator := validator.New()

	loggerMiddleware := middleware.Logger(log)

	userRepository := userRepo.NewPostgresRepository(pg)
	videoRepository := videoRepo.NewPostgresRepository(pg)
	eventRepository := eventRepo.NewPostgresRepository(pg)
	categoryRepository := categoryRepo.NewPostgresRepository(pg)

	authSvc := authService.NewAuthService(userRepository, jwtService, log)
	eventSvc := eventService.NewEventService(eventRepository, log)
	searchSvc := searchService.NewSearchService(videoRepository, log)
	recommendationSvc := recommendationService.NewRecommendationService(videoRepository, eventRepository, redisCache, log)
	analyticsSvc := analyticsService.NewAnalyticsService(eventRepository, videoRepository, userRepository, log)
	categorySvc := categoryService.NewCategoryService(categoryRepository, log)

	authHand := authHandler.NewAuthHandler(authSvc, validator, log)
	videoHand := videoHandler.NewVideoHandler(videoRepository, analyticsSvc, categorySvc, validator, log)
	eventHand := eventHandler.NewEventHandler(eventSvc, validator, log)
	searchHand := searchHandler.NewSearchHandler(searchSvc, analyticsSvc, validator, log)
	recommendationHand := recommendationHandler.NewRecommendationHandler(recommendationSvc, userRepository, validator, log)
	analyticsHand := analyticsHandler.NewAnalyticsHandler(analyticsSvc, validator, log)

	engine := httpRouter.NewRouter(
		loggerMiddleware,
		authHand,
		videoHand,
		eventHand,
		searchHand,
		recommendationHand,
		analyticsHand,
		authSvc,
		log,
		validator,
	)
	engine.Setup()

	app.engine = engine.GetEngine()
	app.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.HTTP.Host, cfg.HTTP.Port),
		Handler:      app.engine,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  time.Minute,
	}

	return app, nil
}

func (app *App) Run() error {
	defer app.cancel()

	go func() {
		app.logger.Info(app.ctx, "HTTP server starting",
			zap.String("host", app.cfg.HTTP.Host),
			zap.String("port", app.cfg.HTTP.Port))

		if err := app.httpServer.ListenAndServe(); err != http.ErrServerClosed {
			app.logger.Error(app.ctx, "Failed to serve HTTP", zap.Error(err))
			app.cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	select {
	case sig := <-quit:
		app.logger.Info(app.ctx, "Received signal", zap.String("signal", sig.String()))
	case <-app.ctx.Done():
		app.logger.Info(app.ctx, "Context cancelled", zap.Error(app.ctx.Err()))
	}

	return app.Shutdown()
}

func (app *App) Shutdown() error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	app.logger.Info(app.ctx, "Starting graceful shutdown")

	if err := app.httpServer.Shutdown(shutdownCtx); err != nil {
		app.logger.Error(app.ctx, "HTTP server shutdown error", zap.Error(err))
	}

	var errs []error
	for _, conn := range app.connections {
		if err := conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close connection: %w", err))
			app.logger.Error(app.ctx, "Failed to close connection", zap.Error(err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}

	app.logger.Info(app.ctx, "Graceful shutdown completed")
	return nil
}

func GetDbConnectionUrl(cfg *config.Config) string {
	return cfg.Database.ConnectionURL()
}
