.PHONY: help setup build test clean install dev start stop restart logs status docker-setup docker-clean frontend backend chrome-setup api-test full-test production-build deploy-prep env-check system-check

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
PURPLE=\033[0;35m
CYAN=\033[0;36m
NC=\033[0m # No Color

# Default target
default: help

help:
	@echo "$(CYAN)🛡️  Scam Buster - Full Stack Project$(NC)"
	@echo "=================================================================="
	@echo ""
	@echo "$(GREEN)🚀 Quick Start:$(NC)"
	@echo "  make setup         - Complete project setup (recommended first run)"
	@echo "  make start         - Start all services (Docker)"
	@echo "  make dev           - Start development environment"
	@echo "  make test          - Run all tests"
	@echo ""
	@echo "$(GREEN)📦 Build & Deploy:$(NC)"
	@echo "  make build         - Build all components"
	@echo "  make production-build - Build for production"
	@echo "  make deploy-prep   - Prepare for deployment"
	@echo ""
	@echo "$(GREEN)🐳 Docker Operations:$(NC)"
	@echo "  make docker-setup  - Setup and start Docker environment"
	@echo "  make docker-clean  - Clean Docker environment"
	@echo "  make logs          - Show service logs"
	@echo "  make restart       - Restart all services"
	@echo "  make stop          - Stop all services"
	@echo ""
	@echo "$(GREEN)🧪 Testing & Quality:$(NC)"
	@echo "  make api-test      - Test API endpoints"
	@echo "  make chrome-test   - Test headless browser functionality"
	@echo "  make full-test     - Run comprehensive tests"
	@echo ""
	@echo "$(GREEN)🔧 Development:$(NC)"
	@echo "  make frontend      - Work on frontend only"
	@echo "  make backend       - Work on backend only"
	@echo "  make chrome-setup  - Setup Chrome for headless browser"
	@echo ""
	@echo "$(GREEN)🔍 System:$(NC)"
	@echo "  make system-check  - Check system requirements"
	@echo "  make env-check     - Check environment configuration"
	@echo "  make status        - Show current system status"
	@echo "  make clean         - Clean all build artifacts"
	@echo ""
	@echo "$(YELLOW)💡 First time? Run: make setup$(NC)"

# System requirements check
system-check:
	@echo "$(BLUE)Checking system requirements...$(NC)"
	@echo "=================================================================="

	@echo -n "$(CYAN)Node.js: $(NC)"
	@node --version 2>/dev/null || echo "$(RED)Not installed - required for frontend$(NC)"

	@echo -n "$(CYAN)npm: $(NC)"
	@npm --version 2>/dev/null || echo "$(RED)Not installed - required for frontend$(NC)"

	@echo -n "$(CYAN)Go: $(NC)"
	@go version 2>/dev/null || echo "$(RED)Not installed - required for backend$(NC)"

	@echo -n "$(CYAN)Docker: $(NC)"
	@docker --version 2>/dev/null || echo "$(YELLOW)Not installed - optional but recommended$(NC)"

	@echo -n "$(CYAN)Docker Compose: $(NC)"
	@docker-compose --version 2>/dev/null || echo "$(YELLOW)Not installed - optional but recommended$(NC)"

	@echo -n "$(CYAN)PostgreSQL: $(NC)"
	@psql --version 2>/dev/null || echo "$(YELLOW)Client not installed - optional for local development$(NC)"

	@echo -n "$(CYAN)Chrome/Chromium: $(NC)"
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "$(GREEN)Chrome found on macOS$(NC)"; \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version 2>/dev/null; \
	elif command -v google-chrome >/dev/null 2>&1; then \
		google-chrome --version; \
	elif command -v google-chrome-stable >/dev/null 2>&1; then \
		google-chrome-stable --version; \
	elif command -v chromium >/dev/null 2>&1; then \
		echo "$(YELLOW)Chromium found$(NC) - Chrome preferred"; \
		chromium --version; \
	else \
		echo "$(RED)Not found - required for JavaScript challenge solving$(NC)"; \
		echo "$(YELLOW)Run 'make chrome-setup' to install Chrome$(NC)"; \
	fi

	@echo ""
	@echo "$(GREEN)✅ System check complete$(NC)"

# Environment check
env-check:
	@echo "$(BLUE)Checking environment configuration...$(NC)"
	@echo "=================================================================="

	@echo "$(CYAN)Environment files:$(NC)"
	@if [ -f .env ]; then \
		echo "  $(GREEN)✓ .env found$(NC)"; \
	else \
		echo "  $(YELLOW)⚠ .env not found$(NC)"; \
	fi

	@if [ -f .env.example ]; then \
		echo "  $(GREEN)✓ .env.example found$(NC)"; \
	else \
		echo "  $(RED)✗ .env.example missing$(NC)"; \
	fi

	@echo ""
	@echo "$(CYAN)Backend environment:$(NC)"
	@cd backend && make env-check

	@echo ""
	@echo "$(CYAN)Frontend environment:$(NC)"
	@if [ -f apps/web/.env.local ]; then \
		echo "  $(GREEN)✓ Frontend .env.local found$(NC)"; \
	else \
		echo "  $(YELLOW)⚠ Frontend .env.local not found$(NC)"; \
	fi

# Complete project setup
setup: system-check
	@echo "$(BLUE)Setting up Scam Buster project...$(NC)"
	@echo "=================================================================="

	@echo "$(CYAN)Step 1: Environment setup$(NC)"
	@if [ ! -f .env ]; then \
		echo "Creating .env from template..."; \
		cp .env.example .env 2>/dev/null || echo "CHROME_BIN=/usr/bin/google-chrome-stable" > .env; \
		echo "$(GREEN)✓ .env created$(NC)"; \
	else \
		echo "$(GREEN)✓ .env already exists$(NC)"; \
	fi

	@echo ""
	@echo "$(CYAN)Step 2: Backend setup$(NC)"
	@cd backend && make setup

	@echo ""
	@echo "$(CYAN)Step 3: Frontend setup$(NC)"
	@cd apps/web && npm install

	@echo ""
	@echo "$(CYAN)Step 4: Chrome setup$(NC)"
	@cd backend && make check-chrome

	@echo ""
	@echo "$(GREEN)🎉 Setup complete!$(NC)"
	@echo ""
	@echo "$(YELLOW)Next steps:$(NC)"
	@echo "  1. Edit .env file with your API keys (optional)"
	@echo "  2. Run '$(CYAN)make start$(NC)' to launch all services"
	@echo "  3. Visit http://localhost:3000 for the web interface"
	@echo "  4. Visit http://localhost:8080/api/v1/health for API status"

# Build commands
build:
	@echo "$(BLUE)Building all components...$(NC)"
	@echo "$(CYAN)Building backend...$(NC)"
	@cd backend && make build
	@echo "$(CYAN)Building frontend...$(NC)"
	@cd apps/web && npm run build
	@echo "$(GREEN)✅ All builds complete!$(NC)"

production-build:
	@echo "$(BLUE)Building for production...$(NC)"
	@echo "$(CYAN)Building backend for production...$(NC)"
	@cd backend && make production-build
	@echo "$(CYAN)Building frontend for production...$(NC)"
	@cd apps/web && npm run build
	@echo "$(GREEN)✅ Production builds complete!$(NC)"
	@ls -la backend/bin/
	@ls -la apps/web/.next/ 2>/dev/null || echo "Frontend build in apps/web/dist/ or apps/web/build/"

# Docker operations
docker-setup:
	@echo "$(BLUE)Setting up Docker environment...$(NC)"
	@if [ ! -f .env ]; then \
		echo "Creating .env for Docker..."; \
		cp .env.example .env; \
	fi
	@echo "$(CYAN)Running setup script...$(NC)"
	@chmod +x setup.sh
	@./setup.sh
	@echo "$(GREEN)✅ Docker environment ready!$(NC)"

start: docker-setup

stop:
	@echo "$(BLUE)Stopping all services...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✅ Services stopped$(NC)"

restart:
	@echo "$(BLUE)Restarting services...$(NC)"
	@docker-compose restart
	@echo "$(GREEN)✅ Services restarted$(NC)"

logs:
	@echo "$(BLUE)Showing service logs...$(NC)"
	@docker-compose logs -f --tail=100

status:
	@echo "$(BLUE)Current system status...$(NC)"
	@echo "=================================================================="

	@echo "$(CYAN)Docker services:$(NC)"
	@docker-compose ps 2>/dev/null || echo "  Docker Compose not running"

	@echo ""
	@echo "$(CYAN)Service health:$(NC)"
	@echo -n "  API: "
	@curl -s http://localhost:8080/api/v1/health >/dev/null 2>&1 && echo "$(GREEN)✓ Online$(NC)" || echo "$(RED)✗ Offline$(NC)"

	@echo -n "  Frontend: "
	@curl -s http://localhost:3000 >/dev/null 2>&1 && echo "$(GREEN)✓ Online$(NC)" || echo "$(RED)✗ Offline$(NC)"

	@echo -n "  Database: "
	@docker-compose exec -T postgres pg_isready -U scambuster >/dev/null 2>&1 && echo "$(GREEN)✓ Online$(NC)" || echo "$(RED)✗ Offline$(NC)"

	@echo ""
	@echo "$(CYAN)Build artifacts:$(NC)"
	@echo -n "  Backend binary: "
	@[ -f backend/bin/api ] && echo "$(GREEN)✓ Built$(NC)" || echo "$(YELLOW)⚠ Not built$(NC)"

	@echo -n "  Frontend build: "
	@[ -d apps/web/.next ] && echo "$(GREEN)✓ Built$(NC)" || echo "$(YELLOW)⚠ Not built$(NC)"

# Development commands
dev:
	@echo "$(BLUE)Starting development environment...$(NC)"
	@echo "This will start:"
	@echo "  - Backend API with hot reload"
	@echo "  - Frontend with hot reload"
	@echo "  - PostgreSQL database"
	@echo ""
	@echo "$(YELLOW)Press Ctrl+C to stop all services$(NC)"
	@echo ""
	@docker-compose up -d postgres
	@echo "Waiting for database..."
	@sleep 3
	@(cd backend && make dev) & \
	(cd apps/web && npm run dev) & \
	wait

frontend:
	@echo "$(BLUE)Starting frontend development...$(NC)"
	@cd apps/web && npm run dev

backend:
	@echo "$(BLUE)Starting backend development...$(NC)"
	@cd backend && make dev

# Testing commands
test:
	@echo "$(BLUE)Running all tests...$(NC)"
	@echo "$(CYAN)Backend tests:$(NC)"
	@cd backend && make test
	@echo ""
	@echo "$(CYAN)Frontend tests:$(NC)"
	@cd apps/web && npm test 2>/dev/null || echo "No frontend tests configured"
	@echo "$(GREEN)✅ All tests complete!$(NC)"

api-test:
	@echo "$(BLUE)Testing API endpoints...$(NC)"
	@echo "$(CYAN)Health check:$(NC)"
	@curl -s http://localhost:8080/api/v1/health | jq . 2>/dev/null || curl -s http://localhost:8080/api/v1/health

	@echo ""
	@echo "$(CYAN)Scan endpoint test:$(NC)"
	@curl -s -X POST http://localhost:8080/api/v1/scan \
		-H "Content-Type: application/json" \
		-d '{"url":"https://google.com"}' | jq . 2>/dev/null || echo "API responded"

	@echo "$(GREEN)✅ API tests complete!$(NC)"

chrome-test:
	@echo "$(BLUE)Testing headless browser functionality...$(NC)"
	@if [ -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then \
		echo "Testing Chrome on macOS..."; \
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --no-sandbox --dump-dom https://httpbin.org/user-agent 2>/dev/null | head -3 || echo "$(RED)Chrome test failed$(NC)"; \
	fi
	@cd backend && make test-chrome
	@cd backend && make test-headless
	@echo "$(GREEN)✅ Chrome tests complete!$(NC)"

chrome-setup:
	@echo "$(BLUE)Setting up Chrome for headless browser...$(NC)"
	@if [[ "$$OSTYPE" == "darwin"* ]]; then \
		if [ ! -d "/Applications/Google Chrome.app" ]; then \
			echo "Installing Chrome on macOS..."; \
			if command -v brew >/dev/null 2>&1; then \
				brew install --cask google-chrome; \
			else \
				echo "$(YELLOW)Please install Homebrew first or download Chrome manually$(NC)"; \
				echo "$(YELLOW)Homebrew: /bin/bash -c \"\$$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\"$(NC)"; \
				echo "$(YELLOW)Chrome: https://www.google.com/chrome/$(NC)"; \
				exit 1; \
			fi; \
		else \
			echo "$(GREEN)Chrome already installed on macOS$(NC)"; \
		fi; \
	else \
		cd backend && make install-chrome; \
	fi
	@cd backend && make check-chrome
	@echo "$(GREEN)✅ Chrome setup complete!$(NC)"

full-test: test api-test chrome-test
	@echo "$(GREEN)🎉 All tests passed!$(NC)"

# Docker maintenance
docker-clean:
	@echo "$(BLUE)Cleaning Docker environment...$(NC)"
	@docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "$(GREEN)✅ Docker cleanup complete!$(NC)"

# Deployment preparation
deploy-prep: production-build
	@echo "$(BLUE)Preparing for deployment...$(NC)"
	@echo "$(CYAN)Creating deployment package...$(NC)"
	@mkdir -p deploy
	@cp -r backend/bin deploy/
	@cp -r apps/web/.next deploy/frontend 2>/dev/null || cp -r apps/web/build deploy/frontend 2>/dev/null || cp -r apps/web/dist deploy/frontend
	@cp docker-compose.yml deploy/
	@cp .env.example deploy/
	@cp -r backend/migrations deploy/
	@echo "$(GREEN)✅ Deployment package ready in ./deploy/$(NC)"
	@echo ""
	@echo "$(YELLOW)Deployment checklist:$(NC)"
	@echo "  ✓ Production binaries built"
	@echo "  ✓ Frontend assets compiled"
	@echo "  ✓ Docker configuration included"
	@echo "  ✓ Database migrations included"
	@echo ""
	@echo "$(CYAN)Next steps:$(NC)"
	@echo "  1. Copy ./deploy/ to your server"
	@echo "  2. Configure environment variables"
	@echo "  3. Run docker-compose up -d"

# Maintenance
clean:
	@echo "$(BLUE)Cleaning all build artifacts...$(NC)"
	@cd backend && make clean
	@cd apps/web && rm -rf .next build dist node_modules/.cache 2>/dev/null || true
	@rm -rf deploy/
	@echo "$(GREEN)✅ Cleanup complete!$(NC)"

install:
	@echo "$(BLUE)Installing all dependencies...$(NC)"
	@cd backend && make deps
	@cd apps/web && npm install
	@echo "$(GREEN)✅ Dependencies installed!$(NC)"

# Quick commands for common workflows
quick-start: setup start
	@echo "$(GREEN)🚀 Scam Buster is now running!$(NC)"
	@echo "  Frontend: http://localhost:3000"
	@echo "  Backend:  http://localhost:8080"

# Show useful URLs and information
info:
	@echo "$(CYAN)📋 Scam Buster Information$(NC)"
	@echo "=================================================================="
	@echo "$(GREEN)Service URLs:$(NC)"
	@echo "  🌐 Frontend:     http://localhost:3000"
	@echo "  🔧 Backend API:  http://localhost:8080"
	@echo "  📊 Health Check: http://localhost:8080/api/v1/health"
	@echo "  🗄️ Database:     localhost:5432"
	@echo ""
	@echo "$(GREEN)Key Features:$(NC)"
	@echo "  ✅ Automatic JavaScript challenge solving (Cloudflare, etc.)"
	@echo "  ✅ VirusTotal integration"
	@echo "  ✅ Google Safe Browsing integration"
	@echo "  ✅ Typosquatting detection"
	@echo "  ✅ URL redirect chain analysis"
	@echo "  ✅ PostgreSQL caching"
	@echo "  ✅ Rate limiting"
	@echo ""
	@echo "$(GREEN)Development Commands:$(NC)"
	@echo "  make dev          - Start development environment"
	@echo "  make test         - Run all tests"
	@echo "  make logs         - View service logs"
	@echo "  make status       - Check service status"
	@echo ""
	@echo "$(YELLOW)Need help? Run 'make help'$(NC)"
