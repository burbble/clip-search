package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	analyticsHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/analytics"
	authHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/auth"
	eventHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/event"
	recommendationHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/recommendation"
	searchHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/search"
	videoHandler "github.com/burbble/clip-search/internal/interfaces/http/handler/video"
	"github.com/burbble/clip-search/internal/interfaces/http/middleware"
	authService "github.com/burbble/clip-search/internal/service/auth"
	"github.com/burbble/clip-search/pkg/logger"
)

type Router struct {
	engine                *gin.Engine
	loggerMiddleware      gin.HandlerFunc
	authHandler           *authHandler.Handler
	videoHandler          *videoHandler.Handler
	eventHandler          *eventHandler.Handler
	searchHandler         *searchHandler.Handler
	recommendationHandler *recommendationHandler.Handler
	analyticsHandler      *analyticsHandler.Handler
	authService           authService.Service
	logger                logger.Interface
	validator             *validator.Validate
}

func NewRouter(
	loggerMiddleware gin.HandlerFunc,
	authHandler *authHandler.Handler,
	videoHandler *videoHandler.Handler,
	eventHandler *eventHandler.Handler,
	searchHandler *searchHandler.Handler,
	recommendationHandler *recommendationHandler.Handler,
	analyticsHandler *analyticsHandler.Handler,
	authService authService.Service,
	logger logger.Interface,
	validator *validator.Validate,
) *Router {
	engine := gin.Default()
	engine.Use(loggerMiddleware)

	return &Router{
		engine:                engine,
		loggerMiddleware:      loggerMiddleware,
		authHandler:           authHandler,
		videoHandler:          videoHandler,
		eventHandler:          eventHandler,
		searchHandler:         searchHandler,
		recommendationHandler: recommendationHandler,
		analyticsHandler:      analyticsHandler,
		authService:           authService,
		logger:                logger,
		validator:             validator,
	}
}

func (r *Router) Setup() {
	r.engine.Use(gin.Recovery())

	api := r.engine.Group("/api/v1")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
	})

	r.setupSwaggerRoutes(api)

	r.setupAuthRoutes(api)

	r.setupVideoRoutes(api)

	r.setupEventRoutes(api)

	r.setupSearchRoutes(api)

	r.setupRecommendationRoutes(api)

	r.setupAnalyticsRoutes(api)

}

func (r *Router) setupAuthRoutes(api *gin.RouterGroup) {
	auth := api.Group("/auth")

	auth.POST("/register", r.authHandler.Register)
	auth.POST("/login", r.authHandler.Login)

	authProtected := auth.Group("/")
	authProtected.Use(middleware.AuthMiddleware(r.authService, r.logger))

	authProtected.GET("/profile", r.authHandler.GetProfile)
}

func (r *Router) setupProtectedRoutes(protected *gin.RouterGroup) {
	admin := protected.Group("/admin")
	admin.Use(middleware.AdminOnlyMiddleware(r.authService, r.logger))

}

func (r *Router) setupVideoRoutes(api *gin.RouterGroup) {
	videos := api.Group("/videos")

	videos.GET("/feed", r.videoHandler.GetVideoFeed)
	videos.GET("/:id", r.videoHandler.GetVideoByID)

}

func (r *Router) setupEventRoutes(api *gin.RouterGroup) {
	events := api.Group("/events")

	events.POST("/", r.eventHandler.CreateEvent)
	events.GET("/users/:user_id/history", r.eventHandler.GetUserHistory)
	events.GET("/sessions/:sessionId/activity", r.eventHandler.GetSessionActivity)
}

func (r *Router) setupSearchRoutes(api *gin.RouterGroup) {
	api.GET("/search", r.searchHandler.SearchVideos)
}

func (r *Router) setupRecommendationRoutes(api *gin.RouterGroup) {
	api.GET("/recommendations", r.recommendationHandler.GetRecommendations)
}

func (r *Router) setupAnalyticsRoutes(api *gin.RouterGroup) {
	analyze := api.Group("/stats")
	analyze.Use(middleware.AuthMiddleware(r.authService, r.logger))
	analyze.Use(middleware.AdminOnlyMiddleware(r.authService, r.logger))

	analyze.GET("/overview", r.analyticsHandler.GetOverviewStats)
}

func (r *Router) setupSwaggerRoutes(api *gin.RouterGroup) {
	api.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func (r *Router) Run(addr string) error {
	return r.engine.Run(addr)
}

func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}
