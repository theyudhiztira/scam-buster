.PHONY: help build run dev test clean docker-up docker-down docker-build docker-rebuild docker-logs docker-clean migrate-up migrate-down migrate-create migrate-version migrate-force db-setup lint fmt deps install-air install-chrome check-chrome test-chrome test-headless setup env-check system-check chrome-debug docker-chrome-test production-build

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

# Default target
default: help

help:
	@echo "$(BLUE)Scam Buster Backend - Make Commands$(NC)"
	@echo "================================================="
	@echo ""
	@echo "$(GREEN)🔧 Development:$(NC)"
	@echo "  make setup         - Complete development setup"
	@echo "  make build         - Build the application binary"
	@echo "  make run           - Run the application locally"
	@echo "  make dev           - Run with Air (live reload)"
	@echo "  make test          - Run all tests"
	@echo "  make test-chrome   - Test Chrome headless functionality"
	@echo "  make test-headless - Test complete headless browser integration"
	@echo ""
	@echo "$(GREEN)🐳 Docker:$(NC)"
	@echo "  make docker-build  - Build Docker images"
	@echo "  make docker-up     - Start all Docker services"
	@echo "  make docker-down   - Stop all Docker services"
	@echo "  make docker-rebuild - Rebuild and restart Docker services"
	@echo "  make docker-logs   - Show Docker container logs"
	@echo "  make docker-clean  - Clean Docker containers and images"
	@echo "  make docker-chrome-test - Test Chrome in Docker environment"
	@echo ""
	@echo "$(GREEN)🗄️  Database:$(NC)"
	@echo "  make db-setup      - Create database and run migrations"
	@echo "  make migrate-up    - Run all pending migrations"
	@echo "  make migrate-down  - Rollback last migration"
	@echo "  make migrate-create NAME=<name> - Create new migration files"
	@echo ""
	@echo "$(GREEN)🌐 Chrome & Browser:$(NC)"
	@echo "  make install-chrome - Install Chrome (Linux/macOS)"
	@echo "  make check-chrome  - Check Chrome installation"
	@echo "  make chrome-debug  - Debug Chrome headless issues"
	@echo ""
	@echo "$(GREEN)🧹 Maintenance:$(NC)"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make lint          - Run linter"
	@echo "  make fmt           - Format code with gofmt"
	@echo "  make deps          - Update dependencies"
	@echo ""
	@echo "$(GREEN)✅ System:$(NC)"
	@echo "  make system-check  - Check system requirements"
	@echo "  make env-check     - Check environment variables"
	@echo "  make production-build - Build for production deployment"

# System requirements check
system-check:
	@echo "$(BLUE)Checking system requirements...$(NC)"
	@echo -n "Go version: "
	@go version 2>/dev/null || (echo "$(RED)Go not installed$(NC)" && exit 1)
	@echo -n "Docker: "
	@docker --version 2>/dev/null || echo "$(YELLOW)Docker not found (optional for local dev)$(NC)"
	@echo -n "Docker Compose: "
	@docker-compose --version 2>/dev/null || echo "$(YELLOW)Docker Compose not found (optional for local dev)$(NC)"
	@echo -n "PostgreSQL client: "
	@psql --version 2>/dev/null || echo "$(YELLOW)psql not found (optional)$(NC)"
	@make check-chrome
	@echo "$(GREEN)System check complete!$(NC)"

# Chrome installation and check
install-chrome:
	@echo "$(BLUE)Installing Chrome...$(NC)"
	@if command -v google-chrome >/dev/null 2>&1; then \
		echo "$(GREEN)Chrome already installed$(NC)"; \
	elif [[ "$$OSTYPE" == "linux-gnu"* ]]; then \
		echo "Installing Chrome on Linux..."; \
		wget -q -O - https://dl.google.com/linux/linux_signing_key.pub | sudo apt-key add -; \
		echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" | sudo tee /etc/apt/sources.list.d/google-chrome.list; \
		sudo apt-get update; \
		sudo apt-get install -y google-chrome-stable; \
	elif [[ "$$OSTYPE" == "darwin"* ]]; then \
		echo "Installing Chrome on macOS..."; \
		if [ ! -d "/Applications/Google Chrome.app" ]; then \
			if command -v brew >/dev/null 2>&1; then \
				brew install --cask google-chrome; \
			else \
				echo "$(YELLOW)Please install Homebrew first: /bin/bash -c \"\$$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\"$(NC)"; \
				echo "$(YELLOW)Or download Chrome manually from https://www.google.com/chrome/$(NC)"; \
			fi; \
		else \
			echo "$(GREEN)Chrome already installed at /Applications/Google Chrome.app$(NC)"; \
		fi; \
	else \
		echo "$(YELLOW)Please install Chrome manually for your OS$(NC)"; \
	fi

check-chrome:
	@echo -n "Chrome installation: "
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "$(GREEN)✓ Chrome found on macOS$(NC)"; \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version 2>/dev/null; \
	elif command -v google-chrome >/dev/null 2>&1; then \
		echo "$(GREEN)✓ google-chrome found$(NC)"; \
		google-chrome --version 2>/dev/null; \
	elif command -v google-chrome-stable >/dev/null 2>&1; then \
		echo "$(GREEN)✓ google-chrome-stable found$(NC)"; \
		google-chrome-stable --version 2>/dev/null; \
	elif command -v chromium >/dev/null 2>&1; then \
		echo "$(YELLOW)⚠ chromium found (Chrome preferred)$(NC)"; \
		chromium --version 2>/dev/null; \
	elif command -v chromium-browser >/dev/null 2>&1; then \
		echo "$(YELLOW)⚠ chromium-browser found (Chrome preferred)$(NC)"; \
		chromium-browser --version 2>/dev/null; \
	else \
		echo "$(RED)✗ Chrome/Chromium not found$(NC)"; \
		echo "$(YELLOW)Run 'make install-chrome' or install manually$(NC)"; \
	fi

test-chrome:
	@echo "$(BLUE)Testing Chrome headless functionality...$(NC)"
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "Testing with Chrome on macOS..."; \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --no-sandbox --dump-dom https://httpbin.org/user-agent 2>/dev/null | head -5 || echo "$(RED)Chrome test failed$(NC)"; \
	elif command -v google-chrome >/dev/null 2>&1; then \
		echo "Testing with google-chrome..."; \
		google-chrome --headless --disable-gpu --no-sandbox --dump-dom https://httpbin.org/user-agent 2>/dev/null | head -5 || echo "$(RED)Chrome test failed$(NC)"; \
	elif command -v google-chrome-stable >/dev/null 2>&1; then \
		echo "Testing with google-chrome-stable..."; \
		google-chrome-stable --headless --disable-gpu --no-sandbox --dump-dom https://httpbin.org/user-agent 2>/dev/null | head -5 || echo "$(RED)Chrome test failed$(NC)"; \
	else \
		echo "$(RED)Chrome not found for testing$(NC)"; \
		exit 1; \
	fi
	@echo "$(GREEN)Chrome headless test completed!$(NC)"

test-headless:
	@echo "$(BLUE)Testing complete headless browser integration...$(NC)"
	@echo "Building test binary..."
	@go build -o bin/headless-test ./cmd/api
	@echo "Running headless browser test..."
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"; \
	else \
		CHROME_BIN=$$(command -v google-chrome || command -v google-chrome-stable); \
	fi; \
	DISPLAY=:99 CHROME_BIN="$$CHROME_BIN" ./bin/headless-test &
	@sleep 3
	@echo "Testing API with JavaScript challenge..."
	@curl -s -X POST http://localhost:8080/api/v1/scan \
		-H "Content-Type: application/json" \
		-d '{"url":"https://httpbin.org/redirect/1"}' | jq . 2>/dev/null || echo "Response received"
	@pkill -f headless-test 2>/dev/null || true
	@echo "$(GREEN)Headless browser integration test completed!$(NC)"

test-chrome-docker:
	@echo "$(BLUE)Testing Chrome integration with Docker environment...$(NC)"
	@if [ ! -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "$(RED)Chrome not found on macOS. Run 'make install-chrome' first$(NC)"; \
		exit 1; \
	fi
	@echo "Starting Docker services for testing..."
	@cd .. && docker-compose up -d postgres
	@sleep 5
	@echo "Testing Chrome with Docker environment..."
	@CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
	DB_HOST=localhost DB_PORT=5432 \
	go run cmd/api/main.go &
	@SERVER_PID=$$!; \
	sleep 5; \
	echo "Testing API with Chrome headless..."; \
	curl -s -X POST http://localhost:8080/api/v1/scan \
		-H "Content-Type: application/json" \
		-d '{"url":"https://httpbin.org/redirect/1"}' | head -3 || echo "API test completed"; \
	kill $$SERVER_PID 2>/dev/null || true; \
	cd .. && docker-compose stop postgres
	@echo "$(GREEN)Chrome-Docker integration test completed!$(NC)"

chrome-debug:
	@echo "$(BLUE)Chrome debugging information...$(NC)"
	@echo "Chrome binaries found:"
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "  macOS Chrome: found at /Applications/Google Chrome.app"; \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version 2>/dev/null; \
	else \
		echo "  macOS Chrome: not found"; \
	fi
	@command -v google-chrome 2>/dev/null && google-chrome --version || echo "  google-chrome: not found"
	@command -v google-chrome-stable 2>/dev/null && google-chrome-stable --version || echo "  google-chrome-stable: not found"
	@command -v chromium 2>/dev/null && chromium --version || echo "  chromium: not found"
	@echo ""
	@echo "Environment variables:"
	@echo "  CHROME_BIN: $${CHROME_BIN:-not set}"
	@echo "  DISPLAY: $${DISPLAY:-not set}"
	@echo "  OS: $${OSTYPE:-unknown}"
	@echo ""
	@echo "Testing Chrome with minimal flags..."
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --no-sandbox --disable-gpu --virtual-time-budget=1000 --run-all-compositor-stages-before-draw about:blank 2>&1 | head -5; \
	elif command -v google-chrome >/dev/null 2>&1; then \
		google-chrome --headless --no-sandbox --disable-gpu --virtual-time-budget=1000 --run-all-compositor-stages-before-draw about:blank 2>&1 | head -5; \
	elif command -v google-chrome-stable >/dev/null 2>&1; then \
		google-chrome-stable --headless --no-sandbox --disable-gpu --virtual-time-budget=1000 --run-all-compositor-stages-before-draw about:blank 2>&1 | head -5; \
	else \
		echo "$(RED)No Chrome binary found for testing$(NC)"; \
	fi

# Environment check
env-check:
	@echo "$(BLUE)Checking environment configuration...$(NC)"
	@echo "Current environment variables:"
	@echo "  DB_HOST: $${DB_HOST:-not set}"
	@echo "  DB_PORT: $${DB_PORT:-not set}"
	@echo "  DB_USER: $${DB_USER:-not set}"
	@echo "  SERVER_PORT: $${SERVER_PORT:-not set}"
	@echo "  CHROME_BIN: $${CHROME_BIN:-not set}"
	@echo "  DISPLAY: $${DISPLAY:-not set}"
	@echo "  VIRUSTOTAL_API_KEY: $${VIRUSTOTAL_API_KEY:+***set***}"
	@echo "  GOOGLE_SAFEBROWSING_API_KEY: $${GOOGLE_SAFEBROWSING_API_KEY:+***set***}"
	@if [ -f .env ]; then \
		echo "$(GREEN)✓ .env file found$(NC)"; \
	else \
		echo "$(YELLOW)⚠ .env file not found$(NC)"; \
	fi

# Complete development setup
setup: system-check env-check deps
	@echo "$(BLUE)Setting up development environment...$(NC)"
	@if [ ! -f .env ]; then \
		echo "Creating .env file from template..."; \
		cp ../.env.example .env 2>/dev/null || echo "CHROME_BIN=/usr/bin/google-chrome-stable" > .env; \
	fi
	@make install-air
	@echo "$(GREEN)Development setup complete!$(NC)"
	@echo "$(YELLOW)Next steps:$(NC)"
	@echo "  1. Update .env file with your configuration"
	@echo "  2. Run 'make docker-up' for full stack"
	@echo "  3. Or run 'make dev' for local development"

# Build commands
build:
	@echo "$(BLUE)Building application...$(NC)"
	@mkdir -p bin
	@CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/api cmd/api/main.go
	@echo "$(GREEN)Build complete: bin/api$(NC)"

production-build:
	@echo "$(BLUE)Building for production...$(NC)"
	@mkdir -p bin
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/api-linux-amd64 cmd/api/main.go
	@CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o bin/api-darwin-amd64 cmd/api/main.go
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-w -s" -o bin/api-windows-amd64.exe cmd/api/main.go
	@echo "$(GREEN)Production builds complete!$(NC)"
	@ls -la bin/

# Run commands
run: env-check
	@echo "$(BLUE)Starting server...$(NC)"
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	go run cmd/api/main.go

dev: env-check install-air
	@echo "$(BLUE)Starting development server with live reload...$(NC)"
	@if [ -f .env.development ]; then \
		echo "Loading environment from .env.development..."; \
		set -a; . ./.env.development; set +a; air; \
	elif [ -f .env ]; then \
		echo "Loading environment from .env..."; \
		set -a; . ./.env; set +a; air; \
	else \
		echo "$(YELLOW)No environment file found, using defaults$(NC)"; \
		air; \
	fi

# Test commands
test:
	@echo "$(BLUE)Running tests...$(NC)"
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out
	@echo "$(GREEN)Tests complete!$(NC)"

# Docker commands
docker-build:
	@echo "$(BLUE)Building Docker images...$(NC)"
	@cd .. && docker-compose build --no-cache
	@echo "$(GREEN)Docker build complete!$(NC)"

docker-up:
	@echo "$(BLUE)Starting Docker Compose services...$(NC)"
	@cd .. && docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5
	@cd .. && docker-compose ps
	@echo "$(GREEN)Services started! Check http://localhost:8080/api/v1/health$(NC)"

docker-down:
	@echo "$(BLUE)Stopping Docker Compose services...$(NC)"
	@cd .. && docker-compose down
	@echo "$(GREEN)Services stopped$(NC)"

docker-rebuild: docker-down docker-build docker-up

docker-logs:
	@echo "$(BLUE)Docker container logs:$(NC)"
	@cd .. && docker-compose logs -f --tail=50

docker-clean:
	@echo "$(BLUE)Cleaning Docker environment...$(NC)"
	@cd .. && docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "$(GREEN)Docker cleanup complete!$(NC)"

docker-chrome-test:
	@echo "$(BLUE)Testing Chrome in Docker environment...$(NC)"
	@cd .. && docker-compose exec backend google-chrome-stable --version || echo "$(RED)Chrome not available in container$(NC)"
	@cd .. && docker-compose exec backend curl -s http://localhost:8080/api/v1/health | jq . || echo "API response received"

# Database commands
db-setup:
	@echo "$(BLUE)Setting up database...$(NC)"
	@createdb -h localhost -U postgres scambuster 2>/dev/null || echo "Database may already exist"
	@make migrate-up
	@echo "$(GREEN)Database setup complete!$(NC)"

migrate-up:
	@echo "$(BLUE)Running migrations...$(NC)"
	@go run cmd/migrate/main.go -cmd=up -path=./migrations
	@echo "$(GREEN)Migrations complete!$(NC)"

migrate-down:
	@echo "$(BLUE)Rolling back last migration...$(NC)"
	@go run cmd/migrate/main.go -cmd=down -path=./migrations

migrate-create:
	@if [ -z "$(NAME)" ]; then echo "$(RED)Error: NAME is required. Usage: make migrate-create NAME=your_migration_name$(NC)"; exit 1; fi
	@timestamp=$$(date +%s); \
	touch migrations/$${timestamp}_$(NAME).up.sql; \
	touch migrations/$${timestamp}_$(NAME).down.sql; \
	echo "$(GREEN)Created migrations/$${timestamp}_$(NAME).up.sql$(NC)"; \
	echo "$(GREEN)Created migrations/$${timestamp}_$(NAME).down.sql$(NC)"

migrate-version:
	@go run cmd/migrate/main.go -cmd=version -path=./migrations

migrate-force:
	@if [ -z "$(VERSION)" ]; then echo "$(RED)Error: VERSION is required. Usage: make migrate-force VERSION=1$(NC)"; exit 1; fi
	@go run cmd/migrate/main.go -cmd=force -version=$(VERSION) -path=./migrations

# Code quality
lint:
	@echo "$(BLUE)Running linter...$(NC)"
	@go vet ./...
	@golangci-lint run 2>/dev/null || echo "$(YELLOW)golangci-lint not installed, using go vet only$(NC)"
	@echo "$(GREEN)Lint complete!$(NC)"

fmt:
	@echo "$(BLUE)Formatting code...$(NC)"
	@go fmt ./...
	@gofmt -s -w .
	@echo "$(GREEN)Format complete!$(NC)"

# Dependencies
deps:
	@echo "$(BLUE)Updating dependencies...$(NC)"
	@go mod download
	@go mod tidy
	@go mod verify
	@echo "$(GREEN)Dependencies updated!$(NC)"

install-air:
	@if ! command -v air >/dev/null 2>&1; then \
		echo "$(BLUE)Installing Air for live reload...$(NC)"; \
		go install github.com/cosmtrek/air@latest; \
		echo "$(GREEN)Air installed successfully!$(NC)"; \
	else \
		echo "$(GREEN)Air already installed$(NC)"; \
	fi

# Cleanup
clean:
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	@rm -rf bin/
	@rm -rf tmp/
	@rm -f coverage.out
	@go clean -cache
	@go clean -testcache
	@echo "$(GREEN)Clean complete!$(NC)"

# Show current status
status:
	@echo "$(BLUE)Current Status:$(NC)"
	@echo "Build artifacts:"
	@ls -la bin/ 2>/dev/null || echo "  No build artifacts found"
	@echo ""
	@echo "Docker status:"
	@cd .. && docker-compose ps 2>/dev/null || echo "  Docker Compose not running"
	@echo ""
	@echo "Go modules:"
	@go list -m all | head -5
	@echo ""
	@make env-check
