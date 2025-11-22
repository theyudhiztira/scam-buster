# Scam Buster Backend API

A high-performance threat intelligence API for detecting fake banking links using a cache-first architecture.

## Features

- **Cache-First Architecture**: Minimizes external API calls by storing results in PostgreSQL with 24-hour TTL
- **Typosquatting Detection**: Levenshtein distance algorithm to identify domain spoofing
- **Redirect Unfurling**: Follows HTTP redirects to reveal final destinations
- **External API Integration**: Stubs for VirusTotal and Google Safe Browsing
- **Production-Ready**: Built with Go 1.21+, Gin framework, and GORM

## Architecture

```
/backend
├── /cmd/api              # Application entry point
├── /internal
│   ├── /core            # Business logic (typosquatting, scanning)
│   ├── /handlers        # HTTP request handlers
│   ├── /models          # Database models
│   ├── /repository      # Data access layer
│   └── /utils           # Utilities (URL normalization, config)
└── /migrations          # SQL schema migrations
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 16+
- Docker & Docker Compose (optional)

## Quick Start

### Using Docker Compose

```bash
# Start the entire stack (PostgreSQL + API)
docker-compose up -d

# View logs
docker-compose logs -f backend

# Stop services
docker-compose down
```

The API will be available at `http://localhost:8080`

### Manual Setup

1. **Install dependencies**

```bash
cd backend
go mod download
```

2. **Set up PostgreSQL**

```bash
# Create database
createdb scambuster

# Run migrations
psql -d scambuster -f migrations/001_initial_schema.sql
```

3. **Configure environment**

```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run database migrations**

```bash
# Migrations run automatically on server start, or run manually:
make migrate-up
```

5. **Install Air for live reload (optional)**

```bash
make install-air
```

6. **Run the server**

```bash
# Option 1: Standard run (auto-runs migrations)
go run cmd/api/main.go

# Option 2: With live reload (recommended for development)
make dev
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `scambuster` |
| `DB_PASSWORD` | Database password | `scambuster_dev_pass` |
| `DB_NAME` | Database name | `scambuster` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `SERVER_PORT` | API server port | `8080` |
| `ENV` | Environment (development/production) | `development` |
| `CACHE_TTL_HOURS` | Cache validity duration | `24` |
| `MAX_REDIRECTS` | Maximum HTTP redirects to follow | `10` |
| `VIRUSTOTAL_API_KEY` | VirusTotal API key (optional) | - |
| `GOOGLE_SAFEBROWSING_API_KEY` | Google Safe Browsing key (optional) | - |

## API Endpoints

### Health Check

```bash
GET /api/v1/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "scam-buster-api",
  "version": "1.0.0"
}
```

### Scan URL

```bash
POST /api/v1/scan
Content-Type: application/json

{
  "url": "https://example-bank.com"
}
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "original_url": "https://example-bank.com",
  "final_url": "https://example-bank.com",
  "verdict": "SUSPICIOUS",
  "risk_score": 65,
  "scan_count": 1,
  "typosquatting_check": {
    "is_suspicious": true,
    "matched_institution": {
      "id": "...",
      "name": "Bank Central Asia",
      "official_domains": ["klikbca.com", "bca.co.id"]
    },
    "similarity_score": 0.87,
    "domain": "example-bank.com",
    "reason": "High similarity to legitimate domain - potential typosquatting"
  },
  "vt_data": {
    "status": "stub",
    "message": "VirusTotal integration not yet implemented"
  },
  "gsb_data": {
    "status": "stub",
    "message": "Google Safe Browsing integration not yet implemented"
  },
  "from_cache": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

## How Cache-First Works

1. **URL Normalization**: Strips tracking parameters, standardizes format
2. **SHA-256 Hashing**: Generates unique hash for cache lookup
3. **Cache Check**: Queries `scan_results` table
4. **If Cached & Fresh** (< 24 hours):
   - Returns cached result immediately
   - Asynchronously increments `scan_count`
   - **No external API calls**
5. **If Missing or Stale**:
   - Unfurls redirects to get final URL
   - Checks typosquatting against whitelist
   - Calls external APIs (VirusTotal, Safe Browsing)
   - Calculates verdict and risk score
   - Saves to database

## Database Schema

### `valid_institutions`
Whitelist of legitimate financial institutions with their official domains.

### `scan_results`
Cache table storing URL scan results with:
- SHA-256 hash for fast lookups
- Verdict: SAFE, SUSPICIOUS, MALICIOUS, UNKNOWN
- Risk score: 0-100
- External API responses (JSONB)
- Scan statistics

## Development

### Live Reload with Air

For development, use Air for automatic rebuilds on file changes:

```bash
# Install Air (one-time setup)
make install-air

# Start development server with live reload
make dev
```

Air will watch for changes in `.go` files and automatically rebuild and restart the server.

**Configuration:** `.air.toml`

### Run Tests

```bash
go test ./...
```

### Build Binary

```bash
go build -o bin/api cmd/api/main.go
```

### Database Migrations

Using **golang-migrate** for database migrations:

```bash
# Run all pending migrations
make migrate-up

# Rollback last migration
make migrate-down

# Create new migration files
make migrate-create NAME=add_users_table

# Check current migration version
make migrate-version

# Force migration to specific version (if dirty)
make migrate-force VERSION=1
```

**Migration files** are in `/migrations` with format:
- `000001_initial_schema.up.sql` (apply migration)
- `000001_initial_schema.down.sql` (rollback migration)

**Auto-migration**: Migrations run automatically when the server starts.

### Available Make Commands

```bash
make help            # Show all available commands
make build           # Build production binary
make run             # Run without live reload
make dev             # Run with Air live reload
make test            # Run tests
make fmt             # Format code
make lint            # Run linter
make install-air     # Install Air for live reload
make clean           # Remove build artifacts
make migrate-up      # Run all pending migrations
make migrate-down    # Rollback last migration
make migrate-create  # Create new migration (NAME=...)
make migrate-version # Show current version
```

## Production Deployment

1. Set `ENV=production`
2. Use strong database credentials
3. Enable SSL mode for PostgreSQL
4. Configure external API keys
5. Set up reverse proxy (Nginx/Traefik)
6. Enable rate limiting
7. Monitor database connection pool

## Security Considerations

- Never commit `.env` files
- Store API keys in secrets manager
- Use prepared statements (GORM handles this)
- Validate all user input
- Rate limit the `/scan` endpoint
- Enable HTTPS in production

## License

Open Source - MIT License