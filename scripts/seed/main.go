package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"

	"github.com/burbble/clip-search/internal/config"
	"github.com/burbble/clip-search/internal/domain/entity"
	eventRepo "github.com/burbble/clip-search/internal/infrastructure/repository/event"
	userRepo "github.com/burbble/clip-search/internal/infrastructure/repository/user"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	"github.com/burbble/clip-search/pkg/postgres"

	"golang.org/x/crypto/bcrypt"
)

const (
	numUsers      = 100
	numCategories = 10
	numVideos     = 1200
	numEvents     = 60000
)

func main() {
	log.Println("Starting data seeding...")

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	log.Println("=================")

	log.Println(cfg.Database.ConnectionURL())
	log.Println(cfg.Database.PoolMinConnections)
	log.Println(cfg.Database.PoolMaxConnections)
	log.Println(cfg.Database.IdleTimeoutMinutes)
	log.Println(cfg.Database.SslMode)
	log.Println(cfg.Database.Host)
	log.Println(cfg.Database.Port)
	log.Println(cfg.Database.Database)
	log.Println(cfg.Database.Username)
	log.Println(cfg.Database.Password)

	log.Println("=================")

	pg, err := postgres.New(
		cfg.Database.ConnectionURL(),
		postgres.MinPoolSize(cfg.Database.PoolMinConnections),
		postgres.MaxPoolSize(cfg.Database.PoolMaxConnections),
		postgres.IdleTimeoutMinutes(time.Duration(cfg.Database.IdleTimeoutMinutes)),
	)
	if err != nil {
		log.Fatalf("PostgreSQL connection error: %s", err)
	}
	defer pg.Close()

	ctx := context.Background()

	userRepository := userRepo.NewPostgresRepository(pg)
	videoRepository := videoRepo.NewPostgresRepository(pg)
	eventRepository := eventRepo.NewPostgresRepository(pg)

	log.Println("Cleaning existing data...")
	err = cleanData(ctx, pg)
	if err != nil {
		log.Fatalf("Error cleaning data: %s", err)
	}
	log.Println("Existing data cleaned.")

	log.Println("Seeding categories...")
	categories, err := seedCategories(ctx, pg)
	if err != nil {
		log.Fatalf("Error seeding categories: %s", err)
	}
	log.Printf("Seeded %d categories.", len(categories))

	log.Println("Seeding users...")
	users, err := seedUsers(ctx, userRepository)
	if err != nil {
		log.Fatalf("Error seeding users: %s", err)
	}
	log.Printf("Seeded %d users.", len(users))

	log.Println("Seeding videos...")
	videos, err := seedVideos(ctx, videoRepository, users, categories)
	if err != nil {
		log.Fatalf("Error seeding videos: %s", err)
	}
	log.Printf("Seeded %d videos.", len(videos))

	log.Println("Seeding events...")
	err = seedEvents(ctx, eventRepository, users, videos)
	if err != nil {
		log.Fatalf("Error seeding events: %s", err)
	}
	log.Printf("Seeded %d events.", numEvents)

	log.Println("Data seeding completed successfully!")
}

func cleanData(ctx context.Context, pg *postgres.Postgres) error {

	_, err := pg.Pool.Exec(ctx, "DELETE FROM events")
	if err != nil {
		return fmt.Errorf("failed to delete events: %w", err)
	}

	_, err = pg.Pool.Exec(ctx, "DELETE FROM videos")
	if err != nil {
		return fmt.Errorf("failed to delete videos: %w", err)
	}

	_, err = pg.Pool.Exec(ctx, "DELETE FROM users")
	if err != nil {
		return fmt.Errorf("failed to delete users: %w", err)
	}

	_, err = pg.Pool.Exec(ctx, "DELETE FROM categories")
	if err != nil {
		return fmt.Errorf("failed to delete categories: %w", err)
	}
	return nil
}

func seedCategories(ctx context.Context, pg *postgres.Postgres) ([]*entity.Category, error) {
	var categories []*entity.Category

	for i := 0; i < numCategories; i++ {
		category := &entity.Category{
			ID:          i + 1,
			Name:        fmt.Sprintf("Category %d", i+1),
			Slug:        fmt.Sprintf("category-%d", i+1),
			Description: fmt.Sprintf("Description for Category %d", i+1),
		}
		_, err := pg.Pool.Exec(ctx, `
			INSERT INTO categories (id, name, slug, description)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, slug = EXCLUDED.slug, description = EXCLUDED.description
		`, category.ID, category.Name, category.Slug, category.Description)
		if err != nil {
			return nil, fmt.Errorf("failed to insert category %d: %w", i+1, err)
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func seedUsers(ctx context.Context, repo userRepo.Repository) ([]*entity.User, error) {
	var users []*entity.User
	password := "password123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	for i := 0; i < numUsers; i++ {
		username := fmt.Sprintf("user%d", i+1)
		email := fmt.Sprintf("user%d@example.com", i+1)
		fullName := fmt.Sprintf("User Full Name %d", i+1)
		user := &entity.User{
			ID:           uuid.New(),
			Email:        email,
			PasswordHash: string(hashedPassword),
			Username:     username,
			FullName:     &fullName,
			Role:         entity.UserRoleUser,
			CreatedAt:    time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
			UpdatedAt:    time.Now(),
		}

		if i == 0 || i == 1 {
			user.Role = entity.UserRoleAdmin
		}

		err := repo.Create(ctx, user)
		if err != nil {
			return nil, fmt.Errorf("failed to create user %s: %w", username, err)
		}
		users = append(users, user)
	}

	return users, nil
}

func seedVideos(ctx context.Context, repo videoRepo.Repository, users []*entity.User, categories []*entity.Category) ([]*entity.Video, error) {
	var videos []*entity.Video

	enTitles := []string{
		"Exploring Go Routines",
		"Building REST APIs with Go",
		"Understanding PostgreSQL in Go",
		"Microservices in Go: A Deep Dive",
		"Go Concurrency Patterns",
		"Effective Error Handling in Go",
		"Testing Go Applications",
		"Deployment Strategies for Go Apps",
		"Go Modules and Dependency Management",
		"Optimizing Go Performance",
	}

	enDescriptions := []string{
		"This video covers advanced Go programming concepts, focusing on goroutines and channels.",
		"Learn how to design and implement robust RESTful APIs using the Go language and popular frameworks.",
		"A comprehensive guide to integrating PostgreSQL databases with your Go applications, including best practices.",
		"Dive into the world of microservices development with Go, covering architecture, communication, and deployment.",
		"Master essential Go concurrency patterns to write efficient and scalable applications.",
		"Understand best practices for error handling in Go to build more reliable applications.",
		"A guide to writing effective unit and integration tests for your Go projects.",
		"Explore various strategies for deploying Go applications to different environments, from bare metal to Kubernetes.",
		"Learn how to manage dependencies and versioning in Go using Go Modules.",
		"Techniques and tools for profiling and optimizing the performance of your Go programs.",
	}

	ruTitles := []string{
		"Изучаем Go Routines",
		"Создание REST API на Go",
		"Понимание PostgreSQL в Go",
		"Микросервисы на Go: Глубокое погружение",
		"Шаблоны конкурентности в Go",
		"Эффективная обработка ошибок в Go",
		"Тестирование Go-приложений",
		"Стратегии развертывания Go-приложений",
		"Go Modules и управление зависимостями",
		"Оптимизация производительности Go",
	}

	ruDescriptions := []string{
		"В этом видео рассматриваются продвинутые концепции программирования на Go, с акцентом на горутины и каналы.",
		"Узнайте, как проектировать и реализовывать надежные RESTful API, используя язык Go и популярные фреймворки.",
		"Полное руководство по интеграции баз данных PostgreSQL с вашими Go-приложениями, включая лучшие практики.",
		"Погрузитесь в мир разработки микросервисов с Go, охватывая архитектуру, коммуникацию и развертывание.",
		"Освойте основные шаблоны конкурентности Go для написания эффективных и масштабируемых приложений.",
		"Изучите лучшие практики обработки ошибок в Go для создания более надежных приложений.",
		"Руководство по написанию эффективных модульных и интеграционных тестов для ваших Go-проектов.",
		"Исследуйте различные стратегии развертывания Go-приложений в различных средах, от голой системы до Kubernetes.",
		"Узнайте, как управлять зависимостями и версионированием в Go с помощью Go Modules.",
		"Методы и инструменты для профилирования и оптимизации производительности ваших Go-программ.",
	}

	for i := 0; i < numVideos; i++ {

		uploader := users[rand.Intn(len(users))]

		category := categories[rand.Intn(len(categories))]

		tags := []string{"go", "programming", "tutorial"}
		if rand.Intn(2) == 0 {
			tags = append(tags, "backend", "database")
		} else {
			tags = append(tags, "frontend", "web")
		}
		if rand.Intn(5) == 0 {
			tags = append(tags, "machine learning")
		}

		languages := []string{"en", "ru"}
		lang := languages[rand.Intn(len(languages))]

		var title string
		var description string

		if lang == "en" {
			title = enTitles[rand.Intn(len(enTitles))]
			description = enDescriptions[rand.Intn(len(enDescriptions))]
		} else {
			title = ruTitles[rand.Intn(len(ruTitles))]
			description = ruDescriptions[rand.Intn(len(ruDescriptions))]
		}

		video := &entity.Video{
			ID:               uuid.New(),
			Title:            fmt.Sprintf("%s (%d)", title, i+1),
			Description:      fmt.Sprintf("%s. Video %d.", description, i+1),
			VideoURL:         "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			ThumbnailURL:     "https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg",
			Duration:         rand.Intn(600) + 60,
			UploaderID:       uploader.ID,
			CategoryID:       category.ID,
			ViewCount:        int64(rand.Intn(1000000)),
			LikeCount:        int64(rand.Intn(100000)),
			DislikeCount:     int64(rand.Intn(10000)),
			CommentCount:     int64(rand.Intn(1000)),
			ShareCount:       int64(rand.Intn(500)),
			AvgWatchTime:     float64(rand.Intn(600)),
			ClickThroughRate: rand.Float64(),
			Tags:             tags,
			Language:         lang,
			CreatedAt:        time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
			UpdatedAt:        time.Now(),
			PublishedAt: func() *time.Time {
				t := time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour)
				return &t
			}(),
		}

		err := repo.Create(ctx, video)
		if err != nil {
			return nil, fmt.Errorf("failed to create video %s: %w", video.Title, err)
		}
		videos = append(videos, video)
	}

	return videos, nil
}

func seedEvents(ctx context.Context, repo eventRepo.Repository, users []*entity.User, videos []*entity.Video) error {

	generatedEventIDs := make(map[string]struct{})

	for i := 0; i < numEvents; i++ {
		eventID := uuid.New().String()

		for {
			if _, exists := generatedEventIDs[eventID]; !exists {
				break
			}
			eventID = uuid.New().String()
		}
		generatedEventIDs[eventID] = struct{}{}

		eventType := []entity.EventType{entity.EventTypeViewStart, entity.EventTypeViewComplete, entity.EventTypeLike, entity.EventTypeSearchQuery, entity.EventTypeClickResult}[rand.Intn(5)]

		var userID *uuid.UUID
		if rand.Intn(2) == 0 && len(users) > 0 {
			uID := users[rand.Intn(len(users))].ID
			userID = &uID
		}

		sessionID := uuid.New()

		var videoID *uuid.UUID
		if eventType != entity.EventTypeSearchQuery && len(videos) > 0 {
			vID := videos[rand.Intn(len(videos))].ID
			videoID = &vID
		}

		var query *string
		if eventType == entity.EventTypeSearchQuery {
			sq := fmt.Sprintf("search query %d", rand.Intn(100))
			query = &sq
		}

		var dwellTime *int
		if eventType == entity.EventTypeViewComplete {
			dw := rand.Intn(300000)
			dwellTime = &dw
		}

		event := &entity.Event{
			EventID:   uuid.MustParse(eventID),
			Type:      eventType,
			UserID:    userID,
			SessionID: sessionID,
			VideoID:   videoID,
			Query:     query,
			DwellTime: dwellTime,
			CreatedAt: time.Now().Add(-time.Duration(rand.Intn(30*24)) * time.Hour),
			TS:        time.Now().Add(-time.Duration(rand.Intn(30*24)) * time.Hour),
		}

		err := repo.Create(ctx, event)
		if err != nil {

			log.Printf("Warning: failed to create event %s: %v\n", event.EventID, err)
		}
	}
	return nil
}
