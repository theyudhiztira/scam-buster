# Docker Setup & Troubleshooting Guide

## 🚀 Quick Start

### Prerequisites
- Docker Engine 20.10+
- Docker Compose 2.0+
- 4GB+ RAM available
- 2GB+ disk space

### Automated Setup
```bash
# Clone and setup everything automatically
./setup.sh

# Or run individual commands
docker-compose build
docker-compose up -d
```

### Manual Setup
```bash
# 1. Copy environment file
cp .env.example .env

# 2. Build images
docker-compose build --no-cache

# 3. Start services
docker-compose up -d

# 4. Check status
docker-compose ps
```

---

## 🔧 Configuration

### Environment Variables
Edit `.env` file for your needs:

```env
# Essential Settings
DB_PASSWORD=your-secure-password
VIRUSTOTAL_API_KEY=your-vt-api-key
GOOGLE_SAFEBROWSING_API_KEY=your-gsb-key

# Performance Tuning
CACHE_TTL_HOURS=24
MAX_REDIRECTS=10
RATE_LIMIT_REQUESTS_PER_MINUTE=60
```

### API Keys (Optional but Recommended)
- **VirusTotal**: [Get API Key](https://www.virustotal.com/gui/my-apikey)
- **Google Safe Browsing**: [Get API Key](https://console.cloud.google.com/apis/credentials)

---

## 🐛 Troubleshooting

### Common Issues

#### 1. "google-chrome: executable file not found"
```bash
# Solution: Rebuild with Chrome dependencies
docker-compose down
docker-compose build --no-cache backend
docker-compose up -d
```

#### 2. "Database connection failed"
```bash
# Check database status
docker-compose logs postgres

# Reset database
docker-compose down -v
docker-compose up -d postgres
```

#### 3. "Permission denied" or Chrome crashes
```bash
# Add to docker-compose.yml under backend service:
shm_size: 2gb
security_opt:
  - seccomp:unconfined
cap_add:
  - SYS_ADMIN
```

#### 4. "Out of memory" during build
```bash
# Increase Docker memory limit to 4GB+
# In Docker Desktop: Settings > Resources > Memory
```

### Headless Browser Issues

#### Chrome Won't Start
```bash
# Check Chrome installation in container
docker-compose exec backend google-chrome-stable --version

# Check Chrome process
docker-compose exec backend ps aux | grep chrome
```

#### JavaScript Challenge Not Solving
```bash
# Test Chrome manually
docker-compose exec backend google-chrome-stable --headless --dump-dom https://google.com

# Check browser logs
docker-compose logs backend | grep -i chrome
```

#### Memory Issues with Chrome
```bash
# Add to docker-compose.yml:
shm_size: 2gb
deploy:
  resources:
    limits:
      memory: 2g
```

### Database Issues

#### Migration Failures
```bash
# Manually run migrations
docker-compose exec backend ./api migrate

# Check migration status
docker-compose exec postgres psql -U scambuster -d scambuster -c "\dt"
```

#### Connection Timeouts
```bash
# Check network connectivity
docker-compose exec backend ping postgres

# Restart database
docker-compose restart postgres
```

### Network Issues

#### Can't Access Services
```bash
# Check port bindings
docker-compose ps
netstat -tulpn | grep -E '(3000|8080|5432)'

# Check firewall rules
sudo ufw status
```

---

## 🧪 Testing

### Health Checks
```bash
# API Health
curl http://localhost:8080/api/v1/health

# Database Health
docker-compose exec postgres pg_isready -U scambuster

# Chrome Health
docker-compose exec backend google-chrome-stable --version
```

### Functionality Tests
```bash
# Test simple scan
curl -X POST http://localhost:8080/api/v1/scan \
  -H "Content-Type: application/json" \
  -d '{"url":"https://google.com"}'

# Test JavaScript challenge (if available)
curl -X POST http://localhost:8080/api/v1/scan \
  -H "Content-Type: application/json" \
  -d '{"url":"https://tinyurl.com/3zea6cje"}'
```

### Performance Testing
```bash
# Load test
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/scan \
    -H "Content-Type: application/json" \
    -d '{"url":"https://example'$i'.com"}' &
done
wait
```

---

## 📊 Monitoring

### Resource Usage
```bash
# Container stats
docker stats

# Service logs
docker-compose logs -f backend
docker-compose logs -f postgres
```

### Debug Mode
```bash
# Enable verbose logging
docker-compose down
echo "LOG_LEVEL=debug" >> .env
docker-compose up -d
```

---

## 🔒 Security

### Production Hardening
```bash
# Use non-root user (already configured)
# Disable unnecessary capabilities
# Use secrets for API keys
# Enable SSL/TLS
```

### Environment Security
```env
# Production .env
ENV=production
DB_SSLMODE=require
RATE_LIMIT_REQUESTS_PER_MINUTE=60

# Use Docker secrets for sensitive data
VIRUSTOTAL_API_KEY_FILE=/run/secrets/vt_api_key
GOOGLE_SAFEBROWSING_API_KEY_FILE=/run/secrets/gsb_api_key
```

---

## 🚀 Production Deployment

### Docker Swarm
```bash
# Initialize swarm
docker swarm init

# Deploy stack
docker stack deploy -c docker-compose.prod.yml scambuster
```

### Kubernetes
```yaml
# Use provided k8s manifests
kubectl apply -f k8s/
```

### Cloud Deployment
- **AWS ECS**: Use provided task definitions
- **Google Cloud Run**: Use containerized images
- **Azure Container Instances**: Deploy directly

---

## 🛠️ Development

### Local Development
```bash
# Mount source code for hot reload
docker-compose -f docker-compose.dev.yml up -d

# Access container shell
docker-compose exec backend bash

# Run tests
docker-compose exec backend go test ./...
```

### Debugging
```bash
# Attach debugger
docker-compose exec backend dlv debug

# Enable debug logs
export LOG_LEVEL=debug
docker-compose up -d
```

---

## 📞 Support

### Log Collection
```bash
# Collect all logs
docker-compose logs > scambuster-logs.txt

# System info
docker system info > system-info.txt
docker-compose config > compose-config.yml
```

### Common Commands
```bash
# Restart everything
docker-compose restart

# Clean rebuild
docker-compose down -v --remove-orphans
docker system prune -f
docker-compose build --no-cache
docker-compose up -d

# Update images
docker-compose pull
docker-compose up -d
```

### Getting Help
1. Check logs: `docker-compose logs backend`
2. Verify environment: `docker-compose config`
3. Test connectivity: `curl localhost:8080/api/v1/health`
4. Review this guide
5. Check GitHub issues

---

## ✅ Success Indicators

Your setup is working correctly if:

- ✅ All containers are running: `docker-compose ps`
- ✅ API health check passes: `curl localhost:8080/api/v1/health`
- ✅ Database accepts connections: `pg_isready -U scambuster`
- ✅ Chrome is installed: `google-chrome-stable --version`
- ✅ Scan requests return results
- ✅ JavaScript challenges are solved automatically

Happy scanning! 🛡️