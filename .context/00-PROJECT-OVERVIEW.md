# Agnos Hospital Middleware - Project Overview

## 🎯 Project Goal
สร้าง Hospital Middleware System API สำหรับค้นหาข้อมูลผู้ป่วยจากระบบ HIS

## 📦 Tech Stack
- **Backend**: Go 1.24 + Gin Framework
- **Frontend**: React 19 + Vite + Tailwind CSS v4
- **Database**: PostgreSQL 16
- **Infrastructure**: Docker Compose + Nginx

## 🏗️ Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                        Nginx (Reverse Proxy)                │
│                         Port: 80/443                        │
└─────────────────┬───────────────────────┬───────────────────┘
                  │                       │
                  ▼                       ▼
┌─────────────────────────┐   ┌─────────────────────────┐
│   React Frontend        │   │   Go API Backend        │
│   Port: 3000            │   │   Port: 8080            │
│   - Login Page          │   │   - /api/staff/*        │
│   - Patient Search      │   │   - /api/patient/*      │
│   - Dashboard           │   │   - JWT Authentication  │
└─────────────────────────┘   └───────────┬─────────────┘
                                          │
                                          ▼
                              ┌─────────────────────────┐
                              │   PostgreSQL            │
                              │   Port: 5432            │
                              │   - hospitals           │
                              │   - staff               │
                              │   - patients            │
                              └─────────────────────────┘
                                          │
                                          ▼
                              ┌─────────────────────────┐
                              │   External HIS API      │
                              │   (Hospital A, B, C...) │
                              └─────────────────────────┘
```

## 📁 Project Structure

```
agnos-hospital/
├── docker-compose.yml
├── .env.example
├── .context/                    # AI Prompts for each phase
│   ├── 00-PROJECT-OVERVIEW.md
│   ├── 01-INFRASTRUCTURE.md
│   ├── 02-DATABASE-SCHEMA.md
│   ├── 03-BACKEND-CORE.md
│   ├── 04-STAFF-MODULE.md
│   ├── 05-PATIENT-MODULE.md
│   ├── 06-UNIT-TESTS.md
│   └── 07-FRONTEND.md
│
├── backend/
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/              # Configuration
│   │   │   └── config.go
│   │   ├── domain/              # Domain entities
│   │   │   ├── hospital.go
│   │   │   ├── staff.go
│   │   │   └── patient.go
│   │   ├── repository/          # Data access layer
│   │   │   ├── interfaces.go
│   │   │   ├── staff_repo.go
│   │   │   ├── patient_repo.go
│   │   │   └── hospital_repo.go
│   │   ├── service/             # Business logic
│   │   │   ├── staff_service.go
│   │   │   ├── patient_service.go
│   │   │   └── auth_service.go
│   │   ├── handler/             # HTTP handlers (Controllers)
│   │   │   ├── staff_handler.go
│   │   │   ├── patient_handler.go
│   │   │   └── response.go
│   │   ├── middleware/          # Auth, logging, etc.
│   │   │   ├── auth.go
│   │   │   └── cors.go
│   │   └── external/            # External API clients
│   │       └── his_client.go
│   ├── pkg/
│   │   ├── database/
│   │   │   └── postgres.go
│   │   └── validator/
│   │       └── validator.go
│   └── migrations/
│       ├── 001_create_hospitals.sql
│       ├── 002_create_staff.sql
│       └── 003_create_patients.sql
│
├── frontend/
│   ├── Dockerfile
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── src/
│   │   ├── main.tsx
│   │   ├── App.tsx
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   ├── services/
│   │   └── types/
│   └── public/
│
└── nginx/
    └── nginx.conf

```

## 🔑 Key Principles (SOLID, DRY, KISS)

1. **Single Responsibility**: แต่ละ module ทำหน้าที่เดียว
2. **Dependency Injection**: ใช้ interface สำหรับ repository/service
3. **Clean Architecture**: แยก layer ชัดเจน (Handler → Service → Repository)
4. **Testable Code**: ทุก layer สามารถ mock และ test ได้

## 📊 Development Phases

| Phase | Description | Duration |
|-------|-------------|----------|
| 1 | Infrastructure Setup (Docker, DB) | 2 hours |
| 2 | Database Schema & Migrations | 1 hour |
| 3 | Backend Core (Config, DB Connection) | 2 hours |
| 4 | Staff Module (Create, Login, JWT) | 3 hours |
| 5 | Patient Module (Search, External API) | 3 hours |
| 6 | Unit Tests | 2 hours |
| 7 | Frontend (React) | 4 hours |

**Total Estimated: ~17 hours**
