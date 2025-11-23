#!/bin/bash

# Scam Buster Docker Environment Setup Script
# This script sets up the complete Docker environment with headless Chrome support

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."

    if ! command_exists docker; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi

    if ! command_exists docker-compose; then
        print_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi

    # Check if Docker daemon is running
    if ! docker info >/dev/null 2>&1; then
        print_error "Docker daemon is not running. Please start Docker first."
        exit 1
    fi

    print_success "Prerequisites check passed!"
}

# Create environment file if it doesn't exist
create_env_file() {
    if [ ! -f .env ]; then
        print_status "Creating environment file..."
        cat > .env << EOF
# Database Configuration
DB_HOST=postgres
DB_PORT=5432
DB_USER=scambuster
DB_PASSWORD=scambuster_dev_pass
DB_NAME=scambuster
DB_SSLMODE=disable

# Server Configuration
SERVER_PORT=8080
ENV=production

# Cache Configuration
CACHE_TTL_HOURS=24
MAX_REDIRECTS=10

# API Keys (Optional - leave empty if not available)
VIRUSTOTAL_API_KEY=
GOOGLE_SAFEBROWSING_API_KEY=

# Rate Limiting
RATE_LIMIT_REQUESTS_PER_MINUTE=10

# Chrome/Headless Browser Configuration
CHROME_BIN=/usr/bin/google-chrome-stable
DISPLAY=:99

# Frontend Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080
EOF
        print_success "Environment file created (.env)"
    else
        print_status "Environment file already exists"
    fi
}

# Build and start services
build_and_start() {
    print_status "Building Docker images..."
    docker-compose build --no-cache

    print_status "Starting services..."
    docker-compose up -d

    print_status "Waiting for services to be healthy..."

    # Wait for database
    print_status "Waiting for database to be ready..."
    timeout=60
    while ! docker-compose exec postgres pg_isready -U scambuster >/dev/null 2>&1; do
        timeout=$((timeout - 1))
        if [ $timeout -eq 0 ]; then
            print_error "Database failed to start within 60 seconds"
            exit 1
        fi
        sleep 1
    done

    # Wait for backend API
    print_status "Waiting for API to be ready..."
    timeout=60
    while ! curl -sf http://localhost:8080/api/v1/health >/dev/null 2>&1; do
        timeout=$((timeout - 1))
        if [ $timeout -eq 0 ]; then
            print_error "API failed to start within 60 seconds"
            docker-compose logs backend
            exit 1
        fi
        sleep 1
    done

    print_success "All services are running!"
}

# Test headless browser functionality
test_headless_browser() {
    print_status "Testing headless browser functionality..."

    # Test with a simple redirect
    response=$(curl -s -X POST http://localhost:8080/api/v1/scan \
        -H "Content-Type: application/json" \
        -d '{"url":"https://httpbin.org/redirect/1"}' 2>/dev/null || echo "")

    if [ -n "$response" ]; then
        print_success "API is responding to scan requests"
    else
        print_warning "API might not be fully ready yet"
    fi
}

# Show service status
show_status() {
    print_status "Service Status:"
    docker-compose ps
    echo ""

    print_status "Service URLs:"
    echo "  🌐 Frontend:  http://localhost:3000"
    echo "  🔧 Backend:   http://localhost:8080"
    echo "  🗄️  Database: localhost:5432"
    echo ""

    print_status "API Endpoints:"
    echo "  📊 Health:    http://localhost:8080/api/v1/health"
    echo "  🔍 Scan:      POST http://localhost:8080/api/v1/scan"
    echo ""

    print_status "Useful Commands:"
    echo "  📋 View logs:     docker-compose logs -f"
    echo "  🔄 Restart:       docker-compose restart"
    echo "  🛑 Stop:          docker-compose down"
    echo "  🗑️  Clean up:      docker-compose down -v --remove-orphans"
}

# Test API functionality
test_api() {
    print_status "Testing API functionality..."

    # Test health endpoint
    if health_response=$(curl -s http://localhost:8080/api/v1/health 2>/dev/null); then
        print_success "Health endpoint working"
        echo "  Response: $health_response"
    else
        print_error "Health endpoint not responding"
        return 1
    fi

    # Test scan endpoint with a simple URL
    print_status "Testing scan endpoint..."
    scan_response=$(curl -s -X POST http://localhost:8080/api/v1/scan \
        -H "Content-Type: application/json" \
        -d '{"url":"https://google.com"}' 2>/dev/null || echo "")

    if [ -n "$scan_response" ] && echo "$scan_response" | grep -q "verdict"; then
        print_success "Scan endpoint working"
        echo "  Sample response received"
    else
        print_warning "Scan endpoint might need more time to initialize"
    fi
}

# Main execution
main() {
    echo "================================"
    echo "🛡️  Scam Buster Setup Script"
    echo "================================"
    echo ""

    check_prerequisites
    create_env_file
    build_and_start

    echo ""
    print_success "Setup completed successfully!"
    echo ""

    show_status

    echo ""
    print_status "Running API tests..."
    test_api

    echo ""
    print_success "🎉 Scam Buster is ready!"
    echo ""
    print_status "The application includes:"
    echo "  ✅ Headless Chrome for JavaScript challenge solving"
    echo "  ✅ Automatic Cloudflare challenge handling"
    echo "  ✅ VirusTotal integration (API key required)"
    echo "  ✅ Google Safe Browsing (API key required)"
    echo "  ✅ Typosquatting detection"
    echo "  ✅ PostgreSQL database with caching"
    echo ""
    print_status "To add API keys, edit the .env file and restart:"
    echo "  nano .env"
    echo "  docker-compose restart backend"
    echo ""
    print_status "View live logs:"
    echo "  docker-compose logs -f backend"
}

# Handle script arguments
case "${1:-}" in
    "stop")
        print_status "Stopping services..."
        docker-compose down
        print_success "Services stopped"
        ;;
    "restart")
        print_status "Restarting services..."
        docker-compose restart
        print_success "Services restarted"
        ;;
    "clean")
        print_status "Cleaning up everything..."
        docker-compose down -v --remove-orphans
        docker system prune -f
        print_success "Cleanup completed"
        ;;
    "logs")
        docker-compose logs -f
        ;;
    "status")
        show_status
        ;;
    "test")
        test_api
        ;;
    *)
        main
        ;;
esac
