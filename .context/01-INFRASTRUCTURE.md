# Phase 1: Infrastructure Setup

## 🎯 Goal
ตั้งค่า Docker Compose พร้อม Nginx, Go Backend, PostgreSQL และ React Frontend

## 📋 Tasks

### Task 1.1: Create docker-compose.yml
```yaml
services:
  - nginx (reverse proxy)
  - backend (go gin)
  - frontend (react vite)
  - postgres (database)
```

### Task 1.2: Create Nginx Config
- Proxy /api/* → backend:8080
- Proxy /* → frontend:3000

### Task 1.3: Create Backend Dockerfile
- Multi-stage build
- Go 1.25
- Hot reload with air (development)

### Task 1.4: Create Frontend Dockerfile
- Node 22 Alpine
- Vite dev server

## 🔧 Environment Variables

```env
# Database
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_USER=agnose_hms
POSTGRES_PASSWORD=your-password-db
POSTGRES_DB=hospital_middleware

# JWT
JWT_SECRET=your-super-secret-key
JWT_EXPIRY=24h

# Server
SERVER_PORT=8080
GIN_MODE=debug
```

## ✅ Acceptance Criteria

1. `docker-compose up` สามารถ start ทุก service ได้
2. http://localhost → แสดง React App
3. http://localhost/api/health → return {"status": "ok"}
4. PostgreSQL สามารถ connect ได้

## 🤖 AI Prompt

```
สร้าง Docker Compose setup สำหรับ Hospital Middleware System:

Tech Stack:
- Go 1.25 + Gin Framework (backend)
- React 19 + Vite + Tailwind CSS v4 (frontend)
- PostgreSQL 16
- Nginx as reverse proxy

Requirements:
1. docker-compose.yml with 4 services: nginx, backend, frontend, postgres
2. Nginx config: proxy /api/* to backend, /* to frontend
3. Backend Dockerfile: multi-stage build, Go 1.25
4. Frontend Dockerfile: Node 22, Vite dev server
5. .env.example with all required environment variables
6. Health check endpoint at /api/health

Follow these principles:
- KISS: Keep configurations simple
- Production-ready structure but dev-friendly
- Proper networking between containers
```

## 📁 Files to Create

```
agnos-hospital/
├── docker-compose.yml
├── docker-compose.dev.yml      # Development overrides
├── .env.example
├── backend/
│   └── Dockerfile
├── frontend/
│   └── Dockerfile
└── nginx/
    └── nginx.conf
```
