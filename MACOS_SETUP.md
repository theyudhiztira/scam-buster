# macOS + Docker Setup Guide

## 🍎 Overview

This guide sets up Scam Buster on macOS using a **hybrid approach**:
- **Chrome**: Installed locally on macOS for headless browser functionality
- **Services**: Run in Docker containers (PostgreSQL, Backend API, Frontend)

This approach provides the best of both worlds: reliable Chrome integration with containerized services.

---

## 🎯 Why This Architecture?

### Local Chrome (macOS)
- ✅ **Better Performance**: Native macOS Chrome runs faster than containerized
- ✅ **Easier Debugging**: Direct access to Chrome binary and logs
- ✅ **Stable Integration**: No Docker sandbox issues with headless browser
- ✅ **Graphics Support**: Better hardware acceleration on macOS

### Docker Services
- ✅ **Consistent Environment**: Same database/backend across all platforms
- ✅ **Easy Management**: Start/stop all services with one command
- ✅ **No Local Dependencies**: No need to install PostgreSQL locally
- ✅ **Production Parity**: Matches production Docker deployment

---

## 🚀 Quick Start

### Automated Setup (Recommended)
```bash
# Run the macOS-specific setup script
./setup-macos.sh

# Or step by step:
make chrome-setup    # Install Chrome
make docker-setup    # Setup and start Docker services
make status          # Check everything is running
```

### Manual Setup
```bash
# 1. Install Chrome
brew install --cask google-chrome

# 2. Install Docker Desktop
brew install --cask docker

# 3. Start Docker Desktop (GUI)
open -a Docker

# 4. Build and start services
docker-compose build
docker-compose up -d

# 5. Verify setup
make status
```

---

## 📋 Prerequisites

### Required Software
- **macOS 10.15+** (Catalina or later)
- **Docker Desktop** for containerized services
- **Google Chrome** for headless browser functionality
- **Homebrew** for package management

### Hardware Requirements
- **8GB+ RAM** (4GB for Docker, 4GB for system)
- **10GB+ Storage** for Docker images and Chrome
- **Internet Connection** for downloading images and testing

### Optional (for local development)
- **Go 1.21+** for backend development
- **Node.js 18+** for frontend development
- **Git** for version control

---

## 🛠️ Step-by-Step Setup

### Step 1: Install Homebrew (if not installed)
```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

### Step 2: Install Docker Desktop
```bash
# Install Docker Desktop
brew install --cask docker

# Start Docker Desktop
open -a Docker

# Wait for Docker to start (check menu bar icon)
docker info  # Should work after Docker starts
```

### Step 3: Install Chrome
```bash
# Install Chrome
brew install --cask google-chrome

# Verify installation
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version
```

### Step 4: Clone and Setup Project
```bash
# Clone repository (if not already done)
git clone <your-repo-url>
cd scam-buster

# Run automated setup
./setup-macos.sh
```

### Step 5: Configure Environment
```bash
# Edit environment file (add API keys if available)
nano .env

# Key settings for macOS:
CHROME_BIN=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome
DB_HOST=postgres  # Docker PostgreSQL
DISPLAY=:99
```

### Step 6: Start Services
```bash
# Build and start all services
docker-compose up -d

# Check status
docker-compose ps
make status
```

---

## 🔧 Configuration

### Environment Variables (.env file)
```env
# Chrome Configuration (Local macOS)
CHROME_BIN=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome
DISPLAY=:99

# Database Configuration (Docker)
DB_HOST=postgres
DB_PORT=5432
DB_USER=scambuster
DB_PASSWORD=scambuster_dev_pass
DB_NAME=scambuster
DB_SSLMODE=disable

# API Configuration (Optional)
VIRUSTOTAL_API_KEY=your_vt_key_here
GOOGLE_SAFEBROWSING_API_KEY=your_gsb_key_here

# Server Configuration
SERVER_PORT=8080
ENV=production
```

### Docker Compose Services
- **postgres**: PostgreSQL database
- **backend**: Go API server with Chrome integration
- **web**: Next.js frontend application

### Chrome Integration
The backend container is configured to:
- Mount the macOS Chrome binary path
- Access the local Chrome installation
- Run headless Chrome for JavaScript challenges
- Handle Cloudflare and bot protection automatically

---

## 🧪 Testing

### Test Chrome Installation
```bash
# Test local Chrome
make test-chrome

# Test Chrome integration with backend
make test-chrome-docker

# Full integration test
make full-test
```

### Test API Endpoints
```bash
# Health check
curl http://localhost:8080/api/v1/health

# Scan a URL (with JavaScript challenge handling)
curl -X POST http://localhost:8080/api/v1/scan \
  -H "Content-Type: application/json" \
  -d '{"url":"https://tinyurl.com/example"}'
```

### Test Frontend
```bash
# Open in browser
open http://localhost:3000
```

---

## 🔄 Development Workflow

### Daily Development
```bash
# Start all services
make start          # or docker-compose up -d

# View logs
make logs           # or docker-compose logs -f

# Stop services
make stop           # or docker-compose down
```

### Local Backend Development
```bash
# Start only database
docker-compose up -d postgres

# Run backend locally with hot reload
cd backend
make dev

# Backend runs locally, uses Chrome locally, connects to Docker PostgreSQL
```

### Frontend Development
```bash
# Start backend services
docker-compose up -d postgres backend

# Run frontend locally
cd apps/web
npm run dev
```

---

## 🐛 Troubleshooting

### Chrome Issues

#### "Chrome not found" Error
```bash
# Check Chrome installation
ls -la "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

# Reinstall Chrome
brew uninstall --cask google-chrome
brew install --cask google-chrome
```

#### Chrome Headless Fails
```bash
# Test Chrome manually
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
  --headless --disable-gpu --no-sandbox --dump-dom https://google.com

# Check permissions
xattr -d com.apple.quarantine "/Applications/Google Chrome.app"
```

#### "Permission denied" Error
```bash
# Fix Chrome permissions
sudo chown -R $(whoami) "/Applications/Google Chrome.app"
chmod +x "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
```

### Docker Issues

#### Docker Not Starting
```bash
# Restart Docker Desktop
pkill -f Docker
open -a Docker

# Check Docker status
docker info
```

#### Container Build Fails
```bash
# Clean rebuild
docker-compose down -v
docker system prune -f
docker-compose build --no-cache
docker-compose up -d
```

#### Database Connection Issues
```bash
# Check PostgreSQL container
docker-compose logs postgres

# Reset database
docker-compose down -v
docker-compose up -d postgres
```

### Performance Issues

#### High Memory Usage
```bash
# Check Docker memory usage
docker stats

# Adjust Docker memory limits in Docker Desktop preferences
# Recommended: 4GB+ memory for Docker Desktop
```

#### Slow Chrome Performance
```bash
# Check Chrome processes
ps aux | grep -i chrome

# Kill hanging Chrome processes
pkill -f "Google Chrome"

# Restart services
make restart
```

---

## 📊 Service URLs

Once everything is running:

| Service | URL | Description |
|---------|-----|-------------|
| Frontend | http://localhost:3000 | Web interface |
| Backend API | http://localhost:8080 | REST API |
| Health Check | http://localhost:8080/api/v1/health | API status |
| Database | localhost:5432 | PostgreSQL (Docker) |
| Chrome | Local binary | Headless browser |

---

## 🔍 Monitoring

### Check Service Status
```bash
# Overall status
make status

# Docker services
docker-compose ps

# Service logs
docker-compose logs backend
docker-compose logs postgres
```

### Chrome Debugging
```bash
# Chrome debug info
make chrome-debug

# Test Chrome functionality
make test-chrome

# View Chrome processes
ps aux | grep -i chrome
```

### Performance Monitoring
```bash
# Docker resource usage
docker stats

# System resources
top -o cpu
```

---

## 🚀 Production Deployment

### Build Production Images
```bash
# Build optimized images
make production-build

# Create deployment package
make deploy-prep
```

### Environment Configuration
```env
# Production .env
ENV=production
DB_SSLMODE=require
RATE_LIMIT_REQUESTS_PER_MINUTE=60
CHROME_BIN=/usr/bin/google-chrome-stable  # Linux production
```

---

## 📚 Additional Resources

### Useful Commands
```bash
# Project management
make help           # Show all commands
make setup          # Initial setup
make start          # Start all services
make stop           # Stop all services
make clean          # Clean build artifacts

# Development
make dev            # Local development
make test           # Run tests
make lint           # Code linting
make fmt            # Code formatting

# Chrome-specific
make install-chrome # Install Chrome
make test-chrome    # Test Chrome
make chrome-debug   # Debug Chrome issues

# Docker-specific
make docker-build   # Build Docker images
make docker-clean   # Clean Docker environment
make logs           # View service logs
```

### File Structure
```
scam-buster/
├── .env                    # Environment configuration
├── docker-compose.yml     # Docker services
├── setup-macos.sh         # macOS setup script
├── Makefile               # Project commands
├── backend/
│   ├── Dockerfile         # Backend container
│   ├── Makefile          # Backend commands
│   └── .env.local        # Local development
└── apps/web/
    ├── Dockerfile        # Frontend container
    └── package.json      # Frontend dependencies
```

### Chrome Paths
- **macOS**: `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`
- **Linux**: `/usr/bin/google-chrome-stable`
- **Windows**: `C:\Program Files\Google\Chrome\Application\chrome.exe`

---

## ❓ FAQ

**Q: Why not run Chrome in Docker?**
A: Chrome in Docker requires complex configurations, special privileges, and often has performance issues. Running Chrome locally is more reliable.

**Q: Can I use Chromium instead of Chrome?**
A: Yes, but Chrome is recommended for better compatibility with bot detection evasion.

**Q: Do I need API keys to test?**
A: No, the application works without API keys. VirusTotal and Safe Browsing are optional.

**Q: Can I run everything locally without Docker?**
A: Yes, but you'd need to install PostgreSQL locally. Docker simplifies service management.

**Q: How do I update Chrome?**
A: Chrome auto-updates, or run: `brew upgrade --cask google-chrome`

---

## 🆘 Support

If you encounter issues:

1. **Check the logs**: `make logs`
2. **Verify Chrome**: `make test-chrome`
3. **Check Docker**: `docker-compose ps`
4. **Run diagnostics**: `make status`
5. **Clean restart**: `make clean && make start`

For persistent issues, collect logs and system information:
```bash
# Collect diagnostic information
make status > debug-info.txt
docker-compose logs > docker-logs.txt
make chrome-debug >> debug-info.txt
```

---

**🎉 You're now ready to run Scam Buster on macOS with automatic JavaScript challenge solving!**