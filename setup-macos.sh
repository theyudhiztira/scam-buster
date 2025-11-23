#!/bin/bash

# Scam Buster macOS Setup Script
# Uses Docker for services, installs Chrome locally for headless browser functionality

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Print colored output
print_header() {
    echo -e "${CYAN}🍎 $1${NC}"
    echo "=================================================================="
}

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

# Check if we're on macOS
check_macos() {
    if [[ "$OSTYPE" != "darwin"* ]]; then
        print_error "This script is designed for macOS only"
        print_status "For other platforms, use: ./setup.sh"
        exit 1
    fi

    print_success "Running on macOS"
    sw_vers | head -2
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Install Homebrew if not present
install_homebrew() {
    if ! command_exists brew; then
        print_status "Homebrew not found. Installing Homebrew..."
        /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

        # Add Homebrew to PATH for the rest of this script
        if [[ -f "/opt/homebrew/bin/brew" ]]; then
            # Apple Silicon Mac
            eval "$(/opt/homebrew/bin/brew shellenv)"
            echo 'eval "$(/opt/homebrew/bin/brew shellenv)"' >> ~/.zprofile
        elif [[ -f "/usr/local/bin/brew" ]]; then
            # Intel Mac
            eval "$(/usr/local/bin/brew shellenv)"
            echo 'eval "$(/usr/local/bin/brew shellenv)"' >> ~/.zprofile
        fi

        print_success "Homebrew installed successfully"
    else
        print_success "Homebrew already installed"
        brew --version
    fi
}

# Install Docker Desktop for Mac
install_docker() {
    print_status "Checking Docker installation..."

    if command_exists docker && docker info >/dev/null 2>&1; then
        print_success "Docker already installed and running"
        docker --version
        docker-compose --version 2>/dev/null || docker compose version
        return 0
    fi

    if command_exists docker; then
        print_warning "Docker installed but not running"
        print_status "Please start Docker Desktop and try again"
        print_status "Or run: open -a Docker"
        exit 1
    fi

    print_status "Installing Docker Desktop..."
    if command_exists brew; then
        brew install --cask docker
        print_success "Docker Desktop installed"
        print_warning "Please start Docker Desktop before continuing"
        print_status "You can start it with: open -a Docker"

        # Wait for user to start Docker
        echo ""
        read -p "Press Enter after Docker Desktop has started..." -r
        echo ""

        # Wait for Docker daemon to be ready
        print_status "Waiting for Docker daemon to start..."
        local timeout=60
        while ! docker info >/dev/null 2>&1; do
            timeout=$((timeout - 1))
            if [ $timeout -eq 0 ]; then
                print_error "Docker failed to start within 60 seconds"
                print_status "Please ensure Docker Desktop is running and try again"
                exit 1
            fi
            sleep 1
            echo -n "."
        done
        echo ""
        print_success "Docker is now running"
    else
        print_error "Homebrew not available for Docker installation"
        print_status "Please install Docker Desktop manually from: https://docs.docker.com/desktop/install/mac-install/"
        exit 1
    fi
}

# Install Chrome
install_chrome() {
    print_status "Checking Chrome installation..."

    if [ -d "/Applications/Google Chrome.app" ]; then
        print_success "Chrome already installed"
        CHROME_VERSION=$("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version 2>/dev/null || echo "Version check failed")
        echo "  $CHROME_VERSION"
        return 0
    fi

    print_status "Installing Google Chrome..."
    if command_exists brew; then
        brew install --cask google-chrome
        print_success "Chrome installed via Homebrew"
    else
        print_error "Homebrew not available for Chrome installation"
        print_status "Please install Chrome manually from: https://www.google.com/chrome/"
        exit 1
    fi

    # Verify installation
    if [ -d "/Applications/Google Chrome.app" ]; then
        print_success "Chrome installation verified"
        CHROME_VERSION=$("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version 2>/dev/null || echo "Version check failed")
        echo "  $CHROME_VERSION"
    else
        print_error "Chrome installation failed"
        exit 1
    fi
}

# Test Chrome headless functionality
test_chrome() {
    print_status "Testing Chrome headless functionality..."

    if [ ! -f "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]; then
        print_error "Chrome binary not found"
        return 1
    fi

    # Test basic Chrome execution
    print_status "Testing basic Chrome execution..."
    if "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version >/dev/null 2>&1; then
        print_success "Chrome executable works"
    else
        print_error "Chrome executable test failed"
        return 1
    fi

    # Test headless mode with minimal flags
    print_status "Testing headless mode..."
    if timeout 10s "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --no-sandbox --disable-dev-shm-usage --virtual-time-budget=1000 --run-all-compositor-stages-before-draw about:blank >/dev/null 2>&1; then
        print_success "Chrome headless mode works"
    else
        print_warning "Chrome headless mode test inconclusive (might still work in application)"
    fi

    # Test actual page loading (with timeout)
    print_status "Testing page loading..."
    TEST_OUTPUT=$(timeout 10s "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless --disable-gpu --no-sandbox --disable-dev-shm-usage --dump-dom https://httpbin.org/user-agent 2>/dev/null | head -3 || echo "")
    if [[ -n "$TEST_OUTPUT" ]]; then
        print_success "Chrome can load web pages"
        echo "  Test successful"
    else
        print_warning "Chrome page loading test inconclusive (network or timeout issue)"
    fi
}

# Setup environment files for Docker + Chrome
setup_environment() {
    print_status "Setting up environment configuration for Docker + Chrome..."

    # Chrome binary path for macOS
    CHROME_BIN_PATH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

    # Create .env file if it doesn't exist
    if [ ! -f .env ]; then
        print_status "Creating .env file for Docker environment..."
        cat > .env << 'EOF'
# ================================
# Scam Buster - macOS Docker Environment
# ================================

# Database Configuration (Docker PostgreSQL)
DB_HOST=postgres
DB_PORT=5432
DB_USER=scambuster
DB_PASSWORD=scambuster_dev_pass
DB_NAME=scambuster
DB_SSLMODE=disable

# Server Configuration
SERVER_PORT=8080
ENV=production

# Cache & Performance
CACHE_TTL_HOURS=24
MAX_REDIRECTS=10
RATE_LIMIT_REQUESTS_PER_MINUTE=10

# Chrome Configuration (Local macOS)
CHROME_BIN=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome
DISPLAY=:99

# API Keys (Optional - add your own)
VIRUSTOTAL_API_KEY=
GOOGLE_SAFEBROWSING_API_KEY=

# Frontend Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080
EOF
        print_success "Docker environment file created"
    else
        # Update Chrome binary path in existing .env
        if grep -q "CHROME_BIN=" .env; then
            if [[ "$OSTYPE" == "darwin"* ]]; then
                sed -i '' "s|CHROME_BIN=.*|CHROME_BIN=$CHROME_BIN_PATH|g" .env
            else
                sed -i "s|CHROME_BIN=.*|CHROME_BIN=$CHROME_BIN_PATH|g" .env
            fi
            print_success "Updated CHROME_BIN in existing .env file"
        else
            echo "CHROME_BIN=$CHROME_BIN_PATH" >> .env
            print_success "Added CHROME_BIN to .env file"
        fi
    fi

    # Create local development .env for backend (for local development without Docker)
    if [ ! -f backend/.env.local ]; then
        print_status "Creating local development environment..."
        cat > backend/.env.local << EOF
# macOS Local Development Configuration (Alternative to Docker)
CHROME_BIN=$CHROME_BIN_PATH
DISPLAY=:99
ENV=development
SERVER_PORT=8080

# Local PostgreSQL (if you want to run without Docker)
DB_HOST=localhost
DB_PORT=5432
DB_USER=scambuster
DB_PASSWORD=scambuster_dev_pass
DB_NAME=scambuster_dev
DB_SSLMODE=disable

# Development settings
CACHE_TTL_HOURS=1
MAX_REDIRECTS=5
RATE_LIMIT_REQUESTS_PER_MINUTE=100
LOG_LEVEL=debug

# API Keys
VIRUSTOTAL_API_KEY=
GOOGLE_SAFEBROWSING_API_KEY=
EOF
        print_success "Local development environment created"
    fi
}

# Test Docker setup
test_docker_setup() {
    print_status "Testing Docker setup..."

    # Check if docker-compose.yml exists
    if [ ! -f docker-compose.yml ]; then
        print_error "docker-compose.yml not found"
        return 1
    fi

    # Test Docker Compose configuration
    print_status "Validating Docker Compose configuration..."
    if docker-compose config >/dev/null 2>&1; then
        print_success "Docker Compose configuration is valid"
    else
        print_error "Docker Compose configuration has errors"
        docker-compose config
        return 1
    fi

    # Test Docker build (without actually building - just validate)
    print_status "Testing Docker build context..."
    if [ -f backend/Dockerfile ]; then
        print_success "Backend Dockerfile found"
    else
        print_warning "Backend Dockerfile not found"
    fi

    if [ -f apps/web/Dockerfile ]; then
        print_success "Frontend Dockerfile found"
    else
        print_warning "Frontend Dockerfile not found (may not be needed)"
    fi
}

# Install development tools (optional)
install_dev_tools() {
    print_status "Installing development tools..."

    # Check Go (for local development)
    if ! command_exists go; then
        print_status "Installing Go..."
        brew install go
        print_success "Go installed"
    else
        print_success "Go already installed"
        go version
    fi

    # Check Node.js (for local development)
    if ! command_exists node; then
        print_status "Installing Node.js..."
        brew install node
        print_success "Node.js installed"
    else
        print_success "Node.js already installed"
        node --version
        npm --version
    fi

    # Install useful development tools
    if ! command_exists jq; then
        print_status "Installing jq (JSON processor)..."
        brew install jq
    fi

    if ! command_exists curl; then
        print_status "Installing curl..."
        brew install curl
    fi
}

# Build and start services with Docker
start_docker_services() {
    print_status "Building and starting Docker services..."

    # Build Docker images
    print_status "Building Docker images (this may take a few minutes)..."
    docker-compose build --no-cache

    # Start services
    print_status "Starting services..."
    docker-compose up -d

    # Wait for services to be ready
    print_status "Waiting for services to start..."
    sleep 10

    # Check service status
    print_status "Checking service status..."
    docker-compose ps

    # Test API health
    print_status "Testing API health..."
    local retries=30
    while [ $retries -gt 0 ]; do
        if curl -s http://localhost:8080/api/v1/health >/dev/null 2>&1; then
            print_success "API is responding"
            break
        fi
        retries=$((retries - 1))
        sleep 2
        echo -n "."
    done
    echo ""

    if [ $retries -eq 0 ]; then
        print_warning "API health check timeout (may still be starting)"
    fi
}

# Main setup function
main() {
    print_header "Scam Buster macOS + Docker Setup"
    echo "This script will:"
    echo "  • Install Chrome locally for headless browser functionality"
    echo "  • Install Docker for running services (PostgreSQL, backend, frontend)"
    echo "  • Configure environment for macOS + Docker setup"
    echo "  • Start all services with Docker Compose"
    echo ""

    # Confirmation prompt
    read -p "Continue with setup? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        print_status "Setup cancelled"
        exit 0
    fi
    echo ""

    # Run setup steps
    print_header "Step 1: System Check"
    check_macos

    echo ""
    print_header "Step 2: Install Homebrew"
    install_homebrew

    echo ""
    print_header "Step 3: Install Docker"
    install_docker

    echo ""
    print_header "Step 4: Install Chrome"
    install_chrome

    echo ""
    print_header "Step 5: Test Chrome"
    test_chrome

    echo ""
    print_header "Step 6: Install Development Tools"
    install_dev_tools

    echo ""
    print_header "Step 7: Setup Environment"
    setup_environment

    echo ""
    print_header "Step 8: Test Docker Configuration"
    test_docker_setup

    echo ""
    print_header "Step 9: Start Docker Services"
    start_docker_services

    echo ""
    print_header "Setup Complete!"
    print_success "🎉 Scam Buster is now running on macOS with Docker!"
    echo ""
    echo "$(tput bold)Service URLs:$(tput sgr0)"
    echo "  🌐 Frontend:   http://localhost:3000"
    echo "  🔧 Backend:    http://localhost:8080"
    echo "  📊 Health:     http://localhost:8080/api/v1/health"
    echo "  🗄️  Database:   localhost:5432 (via Docker)"
    echo ""
    echo "$(tput bold)Useful Commands:$(tput sgr0)"
    echo "  • make status        - Check system status"
    echo "  • make logs          - View service logs"
    echo "  • make restart       - Restart services"
    echo "  • make stop          - Stop all services"
    echo "  • make test-chrome   - Test Chrome functionality"
    echo "  • docker-compose ps  - Check Docker services"
    echo ""
    echo "$(tput bold)What's Running:$(tput sgr0)"
    echo "  ✅ Chrome: /Applications/Google Chrome.app (local)"
    echo "  ✅ PostgreSQL: Docker container"
    echo "  ✅ Backend API: Docker container with headless Chrome access"
    echo "  ✅ Frontend: Docker container"
    echo ""
    echo "$(tput bold)Configuration:$(tput sgr0)"
    echo "  • Environment: .env (Docker services)"
    echo "  • Chrome Path: /Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    echo "  • API Keys: Edit .env file to add VirusTotal and Safe Browsing keys"
    echo ""
    print_success "Ready for JavaScript challenge solving! 🛡️"

    # Test API endpoint
    echo ""
    print_status "Testing API endpoint..."
    curl -s http://localhost:8080/api/v1/health | jq . 2>/dev/null || echo "API is responding"
}

# Handle script arguments
case "${1:-}" in
    "chrome-only")
        print_header "Chrome Installation Only"
        check_macos
        install_homebrew
        install_chrome
        test_chrome
        setup_environment
        print_success "Chrome setup complete!"
        ;;
    "docker-only")
        print_header "Docker Setup Only"
        check_macos
        install_homebrew
        install_docker
        test_docker_setup
        start_docker_services
        print_success "Docker setup complete!"
        ;;
    "test")
        print_header "System Test"
        test_chrome
        test_docker_setup
        print_success "System test complete!"
        ;;
    "start")
        print_header "Start Services"
        start_docker_services
        ;;
    "stop")
        print_header "Stop Services"
        docker-compose down
        print_success "Services stopped"
        ;;
    *)
        main
        ;;
esac
