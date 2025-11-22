# Scam Buster 🛡️

An open-source threat intelligence platform for detecting fake banking links using cache-first architecture.

## 🎯 Overview

Scam Buster helps users identify phishing websites and typosquatted domains that impersonate legitimate financial institutions. The platform leverages a **cache-first architecture** to minimize external API calls while maintaining high accuracy in threat detection.

### Key Features

- ✅ **Cache-First Design**: PostgreSQL-based caching with 24-hour TTL reduces API costs
- 🔍 **Typosquatting Detection**: Levenshtein distance algorithm identifies domain spoofing
- 🔗 **Redirect Unfurling**: Follows HTTP redirects to reveal final destinations
- 🌐 **External API Integration**: VirusTotal & Google Safe Browsing support
- ⚡ **High Performance**: Built with Go and Gin framework
- 🎨 **Modern UI**: Next.js + Tailwind CSS frontend

## 🏗️ Architecture

```
scam-buster/
├── apps/
│   └── web/                 # Next.js Frontend (React + Tailwind)
├── backend/                 # Go API
│   ├── cmd/api/            # Main entry point
│   ├── internal/
│   │   ├── core/           # Business logic
│   │   ├── handlers/       # HTTP handlers
│   │   ├── models/         # Database models
│   │   ├── repository/     # Data access layer
│   │   └── utils/          # Utilities
│   └── migrations/         # SQL schema
└── docker-compose.yml      # Infrastructure setup
```

## 🚀 Quick Start

### Prerequisites

- **Go** 1.21+
- **PostgreSQL** 16+
- **Node.js** 18+ (for frontend)
- **Docker & Docker Compose** (recommended)

### Option 1: Docker Compose (Recommended)

```bash
# Clone the repository
git clone https://github.com/yourusername/scam-buster.git
cd scam-buster

# Start all services
docker-compose up -d

# Check service status
docker-compose ps
```

**Services:**
- Backend API: http://localhost:8080
- Frontend: http://localhost:3000
- PostgreSQL: localhost:5432

### Option 2: Manual Setup

#### 1. Set up PostgreSQL

```bash
# Create database
createdb scambuster

# Run migrations
psql -d scambuster -f backend/migrations/001_initial_schema.sql
```

#### 2. Start Backend

```bash
cd backend

# Install dependencies
go mod download

# Copy environment config
cp .env.example .env

# Run the API
go run cmd/api/main.go
```

#### 3. Start Frontend

```bash
cd apps/web

# Install dependencies
npm install

# Start development server
npm run dev
```

## 📊 Database Schema

### `valid_institutions`
Whitelist of legitimate financial institutions.

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `name` | VARCHAR | Institution name |
| `official_domains` | TEXT[] | Array of legitimate domains |
| `logo_url` | TEXT | Institution logo |

### `scan_results`
Cache table for URL scan results.

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `url_hash` | VARCHAR(64) | SHA-256 hash of normalized URL |
| `original_url` | TEXT | User-submitted URL |
| `final_url` | TEXT | URL after following redirects |
| `verdict` | ENUM | SAFE, SUSPICIOUS, MALICIOUS, UNKNOWN |
| `risk_score` | INTEGER | Risk score (0-100) |
| `vt_data` | JSONB | VirusTotal response |
| `gsb_data` | JSONB | Google Safe Browsing response |
| `scan_count` | INTEGER | Number of scans |
| `created_at` | TIMESTAMP | Creation timestamp |
| `updated_at` | TIMESTAMP | Last update timestamp |

## 🔧 API Endpoints

### Health Check
```http
GET /api/v1/health
```

### Scan URL
```http
POST /api/v1/scan
Content-Type: application/json

{
  "url": "https://suspicious-bank.com"
}
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "original_url": "https://suspicious-bank.com",
  "final_url": "https://suspicious-bank.com",
  "verdict": "SUSPICIOUS",
  "risk_score": 85,
  "scan_count": 1,
  "from_cache": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

## 🧠 How It Works

### Cache-First Flow

1. **URL Normalization**
   - Strips tracking parameters (`utm_*`, `fbclid`, etc.)
   - Converts to lowercase
   - Removes `www.` prefix

2. **SHA-256 Hashing**
   - Generates unique hash for normalized URL
   - Used as cache key

3. **Cache Lookup**
   - Queries `scan_results` table by hash
   - Checks if result is < 24 hours old

4. **Cache Hit**
   - Returns cached result immediately
   - Asynchronously increments `scan_count`
   - **No external API calls**

5. **Cache Miss / Stale Data**
   - **Redirect Unfurling**: Follows redirects (max 10)
   - **Typosquatting Check**: Calculates Levenshtein distance
   - **External APIs**: Calls VirusTotal & Safe Browsing
   - **Verdict Calculation**: Aggregates risk score
   - **Persist**: Saves to database

### Risk Scoring

| Factor | Score | Condition |
|--------|-------|-----------|
| Typosquatting (High) | +60 | Similarity ≥ 85% to legitimate domain |
| Typosquatting (Medium) | +40 | Similarity ≥ 70% |
| VirusTotal | +30 | Positive detections |
| Safe Browsing | +30 | Flagged as unsafe |

**Verdict Mapping:**
- **0-19**: SAFE or UNKNOWN
- **40-69**: SUSPICIOUS
- **70-100**: MALICIOUS

## 🛠️ Development

### Backend

```bash
cd backend

# Run tests
make test

# Format code
make fmt

# Lint
make lint

# Build binary
make build
```

### Frontend

```bash
cd apps/web

# Run tests
npm test

# Build for production
npm run build

# Lint
npm run lint
```

## 📦 Environment Variables

### Backend (`backend/.env`)

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=scambuster
DB_PASSWORD=your_secure_password
DB_NAME=scambuster
DB_SSLMODE=disable

# Server
SERVER_PORT=8080
ENV=development

# Scan Configuration
CACHE_TTL_HOURS=24
MAX_REDIRECTS=10

# External APIs (Optional)
VIRUSTOTAL_API_KEY=your_vt_api_key
GOOGLE_SAFEBROWSING_API_KEY=your_gsb_api_key
```

### Frontend (`apps/web/.env.local`)

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## 🧪 Testing

```bash
# Backend tests
cd backend
go test ./... -v

# Frontend tests
cd apps/web
npm test
```

## 🚢 Production Deployment

### Backend Checklist

- [ ] Set `ENV=production`
- [ ] Use strong database credentials
- [ ] Enable PostgreSQL SSL mode
- [ ] Configure external API keys in secrets manager
- [ ] Set up reverse proxy (Nginx/Traefik)
- [ ] Enable rate limiting
- [ ] Configure CORS for your domain
- [ ] Set up monitoring and logging
- [ ] Enable HTTPS/TLS

### Database Optimization

- [ ] Configure connection pooling
- [ ] Set up automated backups
- [ ] Create read replicas for scaling
- [ ] Monitor cache hit rates
- [ ] Set up query performance monitoring

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Indonesian banking institutions for domain reference
- Go and Gin communities
- Next.js and React teams
- PostgreSQL project

## 📞 Support

- 🐛 [Report Issues](https://github.com/yourusername/scam-buster/issues)
- 💬 [Discussions](https://github.com/yourusername/scam-buster/discussions)
- 📧 Email: support@scambuster.dev

---

**⚠️ Disclaimer**: This tool is for educational and research purposes. Always verify suspicious links through official channels before taking action.