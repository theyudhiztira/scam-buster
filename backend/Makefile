.PHONY: help build run dev test clean docker-up docker-down migrate-up migrate-down migrate-create migrate-version migrate-force db-setup lint fmt install-air

help:
	@echo "Available commands:"
	@echo "  make build        - Build the application binary"
	@echo "  make run          - Run the application"
	@echo "  make test          - Run all tests"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make docker-up     - Start Docker Compose services"
	@echo "  make docker-down   - Stop Docker Compose services"
	@echo "  make migrate-up    - Run all pending migrations"
	@echo "  make migrate-down  - Rollback last migration"
	@echo "  make migrate-create NAME=<name> - Create new migration files"
	@echo "  make migrate-version - Show current migration version"
	@echo "  make migrate-force VERSION=<n> - Force migration to specific version"
	@echo "  make db-setup      - Create database and run migrations"
	@echo "  make lint         - Run linter"
	@echo "  make fmt          - Format code with gofmt"
	@echo "  make dev          - Run with Air (live reload)"
	@echo "  make install-air  - Install Air for live reload"

build:
	@echo "Building application..."
	@go build -o bin/api cmd/api/main.go
	@echo "Build complete: bin/api"

run:
	@echo "Starting server..."
	@go run cmd/api/main.go

test:
	@echo "Running tests..."
	@go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -rf tmp/
	@echo "Clean complete"

docker-up:
	@echo "Starting Docker Compose services..."
	@cd .. && docker-compose up -d
	@echo "Services started"

docker-down:
	@echo "Stopping Docker Compose services..."
	@cd .. && docker-compose down
	@echo "Services stopped"

migrate-up:
	@echo "Running migrations..."
	@go run cmd/migrate/main.go -cmd=up -path=./migrations
	@echo "Migrations complete"

migrate-down:
	@echo "Rolling back last migration..."
	@go run cmd/migrate/main.go -cmd=down -path=./migrations

migrate-create:
	@if [ -z "$(NAME)" ]; then echo "Error: NAME is required. Usage: make migrate-create NAME=your_migration_name"; exit 1; fi
	@timestamp=$$(date +%s); \
	touch migrations/$${timestamp}_$(NAME).up.sql; \
	touch migrations/$${timestamp}_$(NAME).down.sql; \
	echo "Created migrations/$${timestamp}_$(NAME).up.sql"; \
	echo "Created migrations/$${timestamp}_$(NAME).down.sql"

migrate-version:
	@go run cmd/migrate/main.go -cmd=version -path=./migrations

migrate-force:
	@if [ -z "$(VERSION)" ]; then echo "Error: VERSION is required. Usage: make migrate-force VERSION=1"; exit 1; fi
	@go run cmd/migrate/main.go -cmd=force -version=$(VERSION) -path=./migrations

db-setup:
	@echo "Creating database..."
	@createdb -h localhost -U postgres scambuster || true
	@make migrate-up
	@echo "Database setup complete"

lint:
	@echo "Running linter..."
	@go vet ./...
	@echo "Lint complete"

fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@echo "Format complete"

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

install-air:
	@echo "Installing Air for live reload..."
	@go install github.com/cosmtrek/air@latest
	@echo "Air installed successfully"

dev:
	@echo "Starting development server with live reload..."
	@which air > /dev/null || (echo "Air not found. Run 'make install-air' first." && exit 1)
	@if [ -f .env.development ]; then \
		echo "Loading environment from .env.development..."; \
		set -a; . ./.env.development; set +a; air; \
	else \
		echo "Warning: .env.development not found, using .env if available"; \
		if [ -f .env ]; then set -a; . ./.env; set +a; fi; air; \
	fi
