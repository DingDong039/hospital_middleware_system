# Hospital Middleware System

> A modern, full-stack Hospital Management Information System (HIS) middleware for searching and managing patient records across multiple hospital systems.

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)](https://go.dev/)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)](https://react.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker)](https://www.docker.com/)

---

## Overview

Hospital Middleware System เป็นระบบ middleware ที่ช่วยให้เจ้าหน้าที่โรงพยาบาลสามารถค้นหาข้อมูลผู้ป่วยจากหลายโรงพยาบาลได้ในที่เดียว พร้อมระบบรักษาความปลอดภัยด้วย JWT Authentication และ Role-Based Access Control

### Key Features

- Patient search across multiple hospitals
- Secure JWT authentication with bcrypt password hashing
- Role-based access control (Staff/Admin/Doctor)
- External HIS (Hospital Information System) integration
- Real-time data synchronization
- Docker-based deployment (Development & Production)
- RESTful API with standardized responses
- Comprehensive test coverage

### Tech Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.24 + Gin Framework |
| **Frontend** | React 19 + TypeScript + Vite |
| **Database** | PostgreSQL 16 |
| **Cache** | - |
| **Proxy** | Nginx |
| **Container** | Docker + Docker Compose |
| **Styling** | Tailwind CSS v4 |
| **State Management** | Zustand |

---

## Table of Contents

- [Quick Start](#quick-start)
- [Development Setup](#development-setup)
- [Production Deployment](#production-deployment)
- [Project Structure](#project-structure)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Testing](#testing)
- [Environment Variables](#environment-variables)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)

---

## Quick Start

### Prerequisites

- **Docker** 20.10+ & **Docker Compose** 2.0+
- (Optional) **Go** 1.24+ for local backend development
- (Optional) **Node.js** 24+ for local frontend development

### Run with Docker (Recommended)

```bash
# 1. Clone repository
git clone <repository-url>
cd hospital_middleware_system

# 2. Copy environment file
cp .env.example .env

# 3. Start all services
docker-compose up --build

# 4. Access application
# Frontend: http://localhost
# API:      http://localhost/api/v1
# Database: localhost:5432
```

### Default Credentials

**Test Hospitals:**
- Hospital A: `HOSP_A`
- Hospital B: `HOSP_B`
- Hospital C: `HOSP_C`

**Create a staff account:**
1. Go to http://localhost
2. Click "Register"
3. Fill in the form with hospital code (e.g., `HOSP_A`)

**Sample Patient Data:**
- National ID: `1234567890123` (สมชาย ใจดี)
- Phone: `0812345678`

---

## Development Setup

### Option 1: Full Docker Development

```bash
# Start all services with hot reload
docker-compose up

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend

# Stop services
docker-compose down

# Clean up (remove volumes)
docker-compose down -v
```

**Features:**
- Frontend hot reload (Vite dev server)
- Backend hot reload (Air)
- PostgreSQL with auto-migrations
- Nginx reverse proxy

---

### Option 2: Local Development (Without Docker)

#### Backend

```bash
cd backend

# Install dependencies
go mod download

# Run migrations manually
psql -U agnos_hms -d hospital_middleware -f migrations/001_create_hospitals.sql
psql -U agnos_hms -d hospital_middleware -f migrations/002_create_staff.sql
psql -U agnos_hms -d hospital_middleware -f migrations/003_create_patients.sql

# Run with hot reload
go install github.com/cosmtrek/air@latest
air

# Or run directly
go run cmd/main.go

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**Environment:**
Create `backend/.env`:
```env
SERVER_PORT=8080
GIN_MODE=debug
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=agnos_hms
POSTGRES_PASSWORD=your-password
POSTGRES_DB=hospital_middleware
POSTGRES_SSL_MODE=disable
JWT_SECRET=your-super-secret-key
JWT_EXPIRY=24h
```

#### Frontend

```bash
cd frontend

# Install dependencies
npm install

# Start dev server (with hot reload)
npm run dev
# Frontend will be available at http://localhost:5173

# Build for production
npm run build

# Preview production build
npm run preview

# Type checking
npm run type-check

# Lint
npm run lint
```

**Environment:**
Create `frontend/.env`:
```env
VITE_API_URL=http://localhost:8080/api/v1
```

#### Database Only

```bash
# Start only PostgreSQL
docker-compose up postgres

# Connect to database
docker exec -it agnos-postgres psql -U agnos_hms -d hospital_middleware
```

---

## Production Deployment

### Prerequisites

1. Server with Docker installed
2. Domain name (optional)
3. SSL certificate (recommended)

### Steps

```bash
# 1. Copy production environment template
cp .env.prod.example .env

# 2. Generate secure secrets
# JWT Secret (64+ characters)
openssl rand -base64 64

# Database password
openssl rand -base64 32

# 3. Edit .env with secure values
nano .env

# 4. Build and start production services
docker-compose -f docker-compose.prod.yml up -d --build

# 5. Verify all services are healthy
docker-compose -f docker-compose.prod.yml ps

# 6. Check logs
docker-compose -f docker-compose.prod.yml logs -f
```

### Production Environment Variables

**Required:**
```env
# Database
POSTGRES_USER=agnos_hms
POSTGRES_PASSWORD=<CHANGE-ME>
POSTGRES_DB=hospital_middleware
POSTGRES_PORT_EXTERNAL=5432
POSTGRES_SSL_MODE=require

# Backend
SERVER_PORT=8080
GIN_MODE=release

# JWT
JWT_SECRET=<GENERATE-64-CHAR-SECRET>
JWT_EXPIRY=24h

# Frontend
VITE_API_URL=/api/v1

# Nginx
NGINX_PORT=80
```

### Production Features

- **Frontend:** Static build with Nginx, gzip compression, cache headers
- **Backend:** Stripped binary, non-root user, optimized build
- **Database:** Tuned PostgreSQL settings (256MB shared_buffers, 200 connections)
- **Security:** SSL/TLS support, rate limiting, CORS restrictions
- **Health Checks:** Auto-restart unhealthy containers

### Health Check

```bash
# Overall health
curl http://your-domain.com/health

# API health
curl http://your-domain.com/api/v1/health

# Check all containers
docker-compose -f docker-compose.prod.yml ps
```

### Backup & Restore

```bash
# Backup database
docker exec agnos-postgres-prod pg_dump \
  -U agnos_hms hospital_middleware \
  > backup_$(date +%Y%m%d_%H%M%S).sql

# Restore database
docker exec -i agnos-postgres-prod psql \
  -U agnos_hms hospital_middleware \
  < backup.sql
```

### Update Production

```bash
# Pull latest code
git pull origin main

# Rebuild and restart
docker-compose -f docker-compose.prod.yml up -d --build

# Or rebuild specific service
docker-compose -f docker-compose.prod.yml up -d --build backend
```

### Monitoring

```bash
# View real-time logs
docker-compose -f docker-compose.prod.yml logs -f

# View specific service
docker-compose -f docker-compose.prod.yml logs -f backend

# Monitor resource usage
docker stats

# Check disk usage
docker system df
```

---

## Project Structure

```
hospital_middleware_system/
├── backend/                    # Go Backend Service
│   ├── cmd/main.go            # Entry point
│   ├── internal/              # Private application code
│   │   ├── config/            # Configuration
│   │   ├── domain/            # Entities & DTOs
│   │   ├── repository/        # Data access layer
│   │   ├── service/           # Business logic
│   │   ├── handler/           # HTTP handlers
│   │   ├── middleware/        # Auth, CORS, etc.
│   │   └── external/          # External API clients
│   ├── pkg/database/          # Database connection
│   ├── migrations/            # SQL migrations
│   └── Dockerfile             # Dev & Prod images
│
├── frontend/                  # React Frontend
│   ├── src/
│   │   ├── pages/            # Page components
│   │   ├── components/       # Reusable UI components
│   │   ├── services/         # API client
│   │   ├── store/            # Zustand state
│   │   ├── types/            # TypeScript types
│   │   └── hooks/            # Custom hooks
│   └── Dockerfile            # Dev & Prod images
│
├── nginx/                     # Reverse proxy configs
├── docs/                      # Documentation
│   ├── PROJECT-STRUCTURE.md  # Architecture details
│   ├── API-SPECIFICATION.md  # API endpoints
│   └── ER-DIAGRAM.md         # Database schema
│
├── docker-compose.yml         # Development
├── docker-compose.prod.yml    # Production
├── .env.example              # Dev environment template
├── .env.prod.example         # Prod environment template
└── README.md                 # This file
```

**For detailed architecture, see:** [docs/PROJECT-STRUCTURE.md](docs/PROJECT-STRUCTURE.md)

---

## API Documentation

### Base URL
```
Development: http://localhost/api/v1
Production:  https://your-domain.com/api/v1
```

### Quick Reference

| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/health` | GET | No | Health check |
| `/api/v1/hospital/list` | GET | No | List hospitals |
| `/api/v1/staff/create` | POST | No | Register staff |
| `/api/v1/staff/login` | POST | No | Login & get JWT |
| `/api/v1/patient/search` | GET | Yes | Search patients |

### Example: Login

**Request:**
```bash
curl -X POST http://localhost/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123",
    "hospital_code": "HOSP_A"
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2025-11-29T10:30:00Z",
    "staff": {
      "id": "660e8400-e29b-41d4-a716-446655440000",
      "username": "testuser",
      "hospital": {
        "code": "HOSP_A",
        "name_th": "โรงพยาบาล A",
        "name_en": "Hospital A"
      }
    }
  }
}
```

### Example: Search Patients

**Request:**
```bash
TOKEN="your-jwt-token"

curl -X GET "http://localhost/api/v1/patient/search?national_id=1234567890123" \
  -H "Authorization: Bearer $TOKEN"
```

**Response:**
```json
{
  "success": true,
  "message": "Patient search completed",
  "data": {
    "total": 1,
    "source": "database",
    "patients": [
      {
        "id": "770e8400-e29b-41d4-a716-446655440000",
        "patient_hn": "HN001234",
        "national_id": "1234567890123",
        "first_name_th": "สมชาย",
        "last_name_th": "ใจดี",
        "first_name_en": "Somchai",
        "last_name_en": "Jaidee",
        "date_of_birth": "1990-01-15T00:00:00Z",
        "gender": "M",
        "phone_number": "0812345678",
        "email": "somchai@example.com"
      }
    ]
  }
}
```

**For complete API documentation, see:** [docs/API-SPECIFICATION.md](docs/API-SPECIFICATION.md)

---

## Database Schema

### Tables

1. **hospitals** - Hospital registry
2. **staff** - Staff members with credentials
3. **patients** - Patient demographic data

### ER Diagram

```
hospitals (1) ─────< (N) staff
hospitals (1) ─────< (N) patients
```

**Sample Query:**
```sql
-- Search patients by national ID
SELECT *
FROM patients
WHERE hospital_id = '550e8400-e29b-41d4-a716-446655440000'
  AND national_id = '1234567890123';
```

**For complete schema documentation, see:** [docs/ER-DIAGRAM.md](docs/ER-DIAGRAM.md)

---

## Testing

### Backend Tests

```bash
cd backend

# Run all tests
go test ./...

# Verbose output
go test -v ./...

# Run specific package
go test ./internal/service -v

# With coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

**Current Test Coverage:**
- Authentication Service: ✅ JWT generation, password hashing
- Staff Service: ✅ Login, registration, validation
- Patient Service: ✅ Search logic, external HIS integration
- Handlers: ✅ HTTP request/response handling
- Middleware: ✅ JWT authentication

### Frontend Tests (TODO)

Recommended tools:
- **Unit Tests:** Vitest
- **E2E Tests:** Playwright or Cypress

---

## Environment Variables

### Development (.env)

```env
# Server
SERVER_PORT=8080
GIN_MODE=debug

# Database
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_USER=agnos_hms
POSTGRES_PASSWORD=agnos_secret
POSTGRES_DB=hospital_middleware
POSTGRES_SSL_MODE=disable
POSTGRES_PORT_EXTERNAL=5432

# JWT
JWT_SECRET=dev-secret-key-change-in-production
JWT_EXPIRY=24h

# Frontend
VITE_API_URL=/api/v1

# Nginx
NGINX_PORT=80
```

### Production (.env)

```env
# PostgreSQL
POSTGRES_USER=agnos_hms
POSTGRES_PASSWORD=<STRONG-PASSWORD>
POSTGRES_DB=hospital_middleware
POSTGRES_PORT_EXTERNAL=5432
POSTGRES_SSL_MODE=require

# Backend
SERVER_PORT=8080
GIN_MODE=release

# JWT
JWT_SECRET=<GENERATE-WITH-openssl-rand-base64-64>
JWT_EXPIRY=24h

# Frontend
VITE_API_URL=/api/v1

# Nginx
NGINX_PORT=80
```

---

## Troubleshooting

### Common Issues

#### 1. Database Connection Failed

```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# View logs
docker-compose logs postgres

# Recreate database
docker-compose down -v
docker-compose up --build
```

#### 2. Frontend Can't Reach API

```bash
# Test API directly
curl http://localhost/api/v1/health

# Check nginx logs
docker-compose logs nginx

# Verify VITE_API_URL in frontend
echo $VITE_API_URL
```

#### 3. Authentication Failures

- Verify hospital code exists: `HOSP_A`, `HOSP_B`, or `HOSP_C`
- Check password meets minimum 6 characters
- Ensure JWT_SECRET matches between backend and environment
- Check token expiration in browser DevTools

#### 4. API Called Twice (React Strict Mode)

**Development:** React Strict Mode causes double API calls in dev mode. This is normal.

**Production:** Use `docker-compose.prod.yml` which disables Strict Mode:
```bash
docker-compose -f docker-compose.prod.yml up -d
```

#### 5. Port Already in Use

```bash
# Check what's using port 80
netstat -ano | findstr :80

# Stop docker containers
docker-compose down

# Use different port
# Edit docker-compose.yml: ports: - "8080:80"
```

---

## Architecture

### Clean Architecture Layers

```
┌─────────────────────────┐
│   HTTP Layer (Gin)      │  ← Handlers, Middleware
├─────────────────────────┤
│   Service Layer         │  ← Business Logic, JWT
├─────────────────────────┤
│   Repository Layer      │  ← Database Access
├─────────────────────────┤
│   Database (Postgres)   │  ← Data Storage
└─────────────────────────┘
```

### Technology Choices

**Why Go?**
- High performance, low memory footprint
- Excellent concurrency support
- Strong standard library for HTTP servers
- Fast compilation

**Why React 19?**
- Modern features (Server Components ready)
- Large ecosystem
- Excellent TypeScript support

**Why PostgreSQL?**
- ACID compliance
- Advanced indexing (critical for patient search)
- JSON support for flexible data
- Proven reliability in healthcare

**Why Zustand?**
- Lightweight (1KB)
- Simple API
- No boilerplate
- Perfect for small-medium apps

---

## Security

### Implemented

- JWT authentication with HS256
- Bcrypt password hashing (cost 10)
- CORS configuration
- SQL injection prevention (parameterized queries)
- XSS prevention (React escaping)
- Password strength validation (min 6 chars)
- Role-based access control
- Rate limiting (production)

### Recommendations

1. Enable HTTPS with Let's Encrypt
2. Use environment variables for secrets
3. Implement refresh tokens
4. Add 2FA for sensitive operations
5. Enable database SSL in production
6. Implement audit logging
7. Add input sanitization middleware
8. Use security headers (Helmet.js equivalent)

---

## Performance

### Backend Optimizations

- Connection pooling (PostgreSQL)
- Composite indexes on search fields
- Prepared statements
- Minimal JSON marshaling

### Frontend Optimizations

- Code splitting with Vite
- Lazy loading pages
- Optimized images
- Tree shaking

### Production Optimizations

- Frontend: Static build + gzip compression + cache headers
- Backend: Binary stripping (`-ldflags="-s -w"`)
- Database: Tuned PostgreSQL parameters
- Nginx: Rate limiting, caching, compression

---

## Deployment Checklist

### Pre-Production

- [ ] Change all default passwords
- [ ] Generate strong JWT_SECRET (64+ chars)
- [ ] Set `GIN_MODE=release`
- [ ] Enable database SSL (`POSTGRES_SSL_MODE=require`)
- [ ] Configure CORS for specific domains
- [ ] Set up database backups
- [ ] Enable HTTPS/SSL
- [ ] Configure rate limiting
- [ ] Set up monitoring
- [ ] Review logs configuration

### Post-Deployment

- [ ] Test all API endpoints
- [ ] Verify authentication flow
- [ ] Check patient search functionality
- [ ] Monitor resource usage
- [ ] Set up alerting
- [ ] Document runbooks
- [ ] Train support team

---

## Contributing

### Development Workflow

1. Fork repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push to branch: `git push origin feature/amazing-feature`
5. Open Pull Request

### Code Standards

**Backend (Go):**
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Run `go fmt` before commit
- Add tests for new features
- Document public functions

**Frontend (TypeScript):**
- Follow [TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html)
- Use functional components
- Add PropTypes/TypeScript interfaces
- Use Tailwind for styling

---

## License

This project is part of the Hospital Middleware System.

---

## Support & Documentation

### Documentation

- **README.md** - This file (overview & quick start)
- **[docs/PROJECT-STRUCTURE.md](docs/PROJECT-STRUCTURE.md)** - Architecture & codebase structure
- **[docs/API-SPECIFICATION.md](docs/API-SPECIFICATION.md)** - Complete API documentation
- **[docs/ER-DIAGRAM.md](docs/ER-DIAGRAM.md)** - Database schema & relationships
- **[DEPLOYMENT.md](DEPLOYMENT.md)** - Production deployment guide

### Getting Help

1. Check documentation above
2. Review code comments
3. Check test files for examples
4. Search existing issues

---

## Status

| Component | Status | Test Coverage |
|-----------|--------|---------------|
| Backend Core | ✅ Complete | 80%+ |
| Frontend | ✅ Complete | - |
| Database | ✅ Complete | N/A |
| API Endpoints | ✅ Complete | 100% |
| Authentication | ✅ Complete | 100% |
| Docker Setup | ✅ Complete | N/A |
| Documentation | ✅ Complete | N/A |
| Production Ready | ✅ Yes | - |

---

## Changelog

### v1.0.0 (2025-11-27)
- Initial release
- Complete backend API
- React frontend with TypeScript
- Docker development & production setup
- JWT authentication
- Patient search functionality
- Comprehensive documentation

---

**Built with Go, React, TypeScript, and PostgreSQL**

*Last Updated: 2025-11-28*
