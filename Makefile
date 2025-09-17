.PHONY: up down migrate postgres recreate-db build logs install-migrate create-migration migrate-up migrate-down migrate-force migrate-version psql

DOCKER_COMPOSE ?= $(shell command -v docker-compose >/dev/null 2>&1 && echo "docker-compose" || (command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1 && echo "docker compose" || echo "none"))

ifeq ($(DOCKER_COMPOSE),none)
$(error Neither 'docker compose' nor 'docker-compose' found in PATH. Please install Docker Compose.)
endif

DC=$(DOCKER_COMPOSE)
NETWORK=$(PROJECT_NAME)

include .env
export

MIGRATE=migrate
MIGRATIONS_DIR=migrations
MIGRATIONS_URL=postgres://postgres_clip_search_service:postgres_clip_search_service@localhost:4000/postgres_clip_search_service?sslmode=disable

up:
	$(DC) up

down:
	$(DC) down -v

build:
	$(DC) build

rebuild:
	$(DC) up --build

delete:
	docker compose down --volumes --rmi all

logs:
	$(DC) logs -f

postgres:
	$(DC) up -d postgres
	@until docker exec clip-search-postgres pg_isready -U $(DB_USERNAME) -d $(DB_DATABASE); do \
		echo "Waiting for postgres..."; \
		sleep 2; \
	done

recreate-db: postgres
	docker exec $$(docker ps -q -f name=postgres) dropdb -U $(DB_USERNAME) --if-exists $(DB_DATABASE)
	docker exec $$(docker ps -q -f name=postgres) createdb -U $(DB_USERNAME) $(DB_DATABASE)

migrate: postgres
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_URL)" up

create-migration:
	@read -p "Enter migration name: " name; \
	$(MIGRATE) create -ext sql -dir $(MIGRATIONS_DIR) -seq $$name

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_URL)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_URL)" down

migrate-force:
	@read -p "Enter version: " version; \
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_URL)" force $$version

migrate-version:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(MIGRATIONS_URL)" version

install-tools:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/swaggo/swag/cmd/swag@latest

seed:
	go run scripts/seed/main.go

lint:
	golangci-lint run ./...

test:
	go test -v ./internal/service/search

fmt:
	go fmt ./...

restart-app:
	$(DC) restart clip-search

app-logs:
	$(DC) logs -f clip-search

mock-gen:
	mockgen -source=internal/domain/repository/repository.go -destination=internal/domain/repository/mocks/repository_mock.go

db-logs:
	$(DC) logs -f clip-search-postgres

swagger-fmt:
	swag fmt -g cmd/api/main.go

swagger-gen:
	swag init -g cmd/api/main.go -o docs

psql:
	docker exec -it clip-search-postgres psql -U $(DB_USERNAME) -d $(DB_DATABASE)

init: migrate build up

reset: down recreate-db migrate up

clean:
	$(DC) down -v
	rm -rf postgres_data

help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run           - Run the application"
	@echo "  make test          - Run tests only one service for DEMOSTRATION"
	@echo "  make migrate-up    - Run database migrations"
	@echo "  make migrate-down  - Rollback database migrations"
	@echo "  make lint          - Run linters"
	@echo "  make fmt           - Format code"
	@echo "  make init          - Initialize project"
	@echo "  make clean-all     - Clean everything"
	@echo "  make reset         - Reset database and run migrations"
	@echo "  make start         - Start application"
	@echo "  make restart-app   - Restart application"
	@echo "  make app-logs      - Show application logs"
	@echo "  make db-logs       - Show database logs"
	@echo "  make mock-gen      - Generate mocks"
	@echo "  make swagger-gen   - Generate swagger documentation"
	@echo "  make postgres      - Start PostgreSQL"
	@echo "  make recreate-db   - Recreate database"
	@echo "  make migrate       - Run migrations"
	@echo "  make create-migration - Create a new migration"
	@echo "  make migrate-up    - Run migrations up"
	@echo "  make migrate-down  - Run migrations down"
	@echo "  make migrate-force - Force a migration"
	@echo "  make migrate-version - Show current migration version"
	@echo "  make psql          - Enter PostgreSQL shell inside container"
