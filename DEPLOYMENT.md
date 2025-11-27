# 🚀 Production Deployment Guide

## 📋 สารบัญ
- [ความแตกต่าง Development vs Production](#ความแตกต่าง-development-vs-production)
- [การเตรียมความพร้อม](#การเตรียมความพร้อม)
- [Production Deployment](#production-deployment)
- [การตรวจสอบสุขภาพ](#การตรวจสอบสุขภาพ)
- [การจัดการและบำรุงรักษา](#การจัดการและบำรุงรักษา)

---

## 🔄 ความแตกต่าง Development vs Production

| คุณสมบัติ | Development | Production |
|----------|-------------|------------|
| **Frontend Build** | Vite Dev Server | Static Build + Nginx |
| **Backend Binary** | Full debug symbols | Stripped (-ldflags="-s -w") |
| **Backend User** | root | non-root (appuser) |
| **React Strict Mode** | เปิด (API ยิง 2 รอบ) | ปิด (API ยิง 1 รอบ) |
| **Hot Reload** | ✅ | ❌ |
| **File Size** | ใหญ่ | เล็ก (minified) |
| **Performance** | ช้า | เร็ว |
| **Gin Mode** | debug | release |
| **PostgreSQL SSL** | disable | require |
| **Rate Limiting** | ❌ | ✅ |
| **Compression** | ❌ | ✅ (gzip) |
| **Cache Headers** | ❌ | ✅ |
| **Health Checks** | ❌ | ✅ |

---

## 📦 การเตรียมความพร้อม

### 1. สร้างไฟล์ Environment

```bash
# คัดลอกจาก template
cp .env.prod.example .env

# แก้ไขค่าต่างๆ
nano .env
```

### 2. ตั้งค่า Environment Variables ที่สำคัญ

```bash
# สร้าง JWT Secret แบบสุ่ม
openssl rand -base64 64

# สร้างรหัสผ่าน PostgreSQL ที่ปลอดภัย
openssl rand -base64 32
```

**ตัวอย่างไฟล์ .env สำหรับ Production:**

```env
# PostgreSQL
POSTGRES_USER=agnos_prod
POSTGRES_PASSWORD=xY9#mK2$pL5@nQ8wR3vT7
POSTGRES_DB=hospital_middleware_prod
POSTGRES_PORT_EXTERNAL=5432
POSTGRES_SSL_MODE=require

# Backend
SERVER_PORT=8080
GIN_MODE=release

# Frontend
VITE_API_URL=/api/v1

# Nginx
NGINX_PORT=80

# JWT
JWT_SECRET=7f8e9d0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e
JWT_EXPIRY=24h

# Internal
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
```

---

## 🚀 Production Deployment

### วิธีที่ 1: Docker Compose (แนะนำ)

```bash
# Build และรัน production
docker-compose -f docker-compose.prod.yml up -d

# ดู logs
docker-compose -f docker-compose.prod.yml logs -f

# หยุดระบบ
docker-compose -f docker-compose.prod.yml down

# หยุดและลบ volumes (ระวัง! จะลบข้อมูลทั้งหมด)
docker-compose -f docker-compose.prod.yml down -v
```

### วิธีที่ 2: Build แยกส่วน

```bash
# Build Frontend
cd frontend
docker build -f Dockerfile.prod -t agnos-frontend:prod .

# Build Backend
cd ../backend
docker build -t agnos-backend:prod .

# Run ด้วย docker-compose
cd ..
docker-compose -f docker-compose.prod.yml up -d
```

### วิธีที่ 3: Manual Build & Run

```bash
# Frontend (local build)
cd frontend
npm ci
npm run build
npm run preview

# Backend (local run)
cd ../backend
go build -o main cmd/main.go
./main
```

---

## 🏥 การตรวจสอบสุขภาพ

### 1. ตรวจสอบ Container Status

```bash
docker-compose -f docker-compose.prod.yml ps
```

คุณควรเห็น:
```
NAME                    STATUS
agnos-nginx-prod        Up (healthy)
agnos-backend-prod      Up (healthy)
agnos-frontend-prod     Up (healthy)
agnos-postgres-prod     Up (healthy)
```

### 2. Health Check Endpoints

```bash
# Overall health
curl http://localhost/health

# Backend health
curl http://localhost/api/v1/health

# Frontend health
curl http://localhost:80/health
```

### 3. ตรวจสอบ Logs

```bash
# ทุก services
docker-compose -f docker-compose.prod.yml logs -f

# เฉพาะ backend
docker-compose -f docker-compose.prod.yml logs -f backend

# เฉพาะ frontend
docker-compose -f docker-compose.prod.yml logs -f frontend

# เฉพาะ nginx
docker-compose -f docker-compose.prod.yml logs -f nginx
```

---

## 🔧 การจัดการและบำรุงรักษา

### Update Application

```bash
# Pull latest code
git pull origin main

# Rebuild และ restart
docker-compose -f docker-compose.prod.yml up -d --build

# หรือ rebuild เฉพาะ service
docker-compose -f docker-compose.prod.yml up -d --build frontend
```

### Database Backup

```bash
# Backup database
docker exec agnos-postgres-prod pg_dump -U agnos_prod hospital_middleware_prod > backup_$(date +%Y%m%d_%H%M%S).sql

# Restore database
docker exec -i agnos-postgres-prod psql -U agnos_prod hospital_middleware_prod < backup.sql
```

### View Resource Usage

```bash
# ดูการใช้ทรัพยากร
docker stats

# ดู disk usage
docker system df
```

### Clean Up

```bash
# ลบ images ที่ไม่ได้ใช้
docker image prune -a

# ลบ volumes ที่ไม่ได้ใช้
docker volume prune

# ลบทั้งหมด (ระวัง!)
docker system prune -a --volumes
```

---

## 🔐 Security Checklist

- [ ] เปลี่ยน `POSTGRES_PASSWORD` เป็นรหัสที่ปลอดภัย
- [ ] เปลี่ยน `JWT_SECRET` เป็นค่าสุ่มที่ยาวพอ (64+ characters)
- [ ] ตั้ง `GIN_MODE=release`
- [ ] เปิด `POSTGRES_SSL_MODE=require`
- [ ] ไม่ commit ไฟล์ `.env` เข้า git
- [ ] ตั้ง firewall rules สำหรับ production
- [ ] ตั้ง HTTPS/SSL certificate (แนะนำ Let's Encrypt)
- [ ] Review nginx rate limiting settings

---

## 🐛 Troubleshooting

### API ยิงซ้ำ 2 รอบ?
- ตรวจสอบว่าใช้ `docker-compose.prod.yml` หรือไม่
- Production build จะปิด React Strict Mode อัตโนมัติ

### Frontend ไม่แสดง?
```bash
# ตรวจสอบ logs
docker-compose -f docker-compose.prod.yml logs frontend

# ตรวจสอบว่า build สำเร็จ
docker-compose -f docker-compose.prod.yml exec frontend ls -la /usr/share/nginx/html
```

### Backend ไม่เชื่อมต่อ Database?
```bash
# ตรวจสอบว่า postgres พร้อม
docker-compose -f docker-compose.prod.yml logs postgres

# ทดสอบเชื่อมต่อ
docker-compose -f docker-compose.prod.yml exec backend wget -O- http://postgres:5432
```

### Nginx Error 502?
```bash
# ตรวจสอบว่า backend/frontend ทำงาน
docker-compose -f docker-compose.prod.yml ps

# ตรวจสอบ nginx config
docker-compose -f docker-compose.prod.yml exec nginx nginx -t
```

---

## 📊 Monitoring

### ติดตาม Logs แบบ Real-time

```bash
# ทุก services
docker-compose -f docker-compose.prod.yml logs -f --tail=100

# Filter errors only
docker-compose -f docker-compose.prod.yml logs -f | grep -i error
```

### Database Monitoring

```bash
# เชื่อมต่อ PostgreSQL
docker exec -it agnos-postgres-prod psql -U agnos_prod -d hospital_middleware_prod

# SQL Commands
SELECT * FROM pg_stat_activity;
SELECT * FROM pg_stat_database;
```

---

## 🎯 Performance Tips

### Backend Optimizations
1. **Binary Stripping**: ใช้ `-ldflags="-s -w"` ลดขนาด binary ~30-40%
2. **Trimpath**: เอา filesystem paths ออกจาก binary เพื่อความปลอดภัย
3. **Non-root User**: รัน backend ด้วย user `appuser` (UID 1000) เพื่อความปลอดภัย
4. **CGO Disabled**: Build แบบ static binary ไม่ต้องพึ่ง C libraries

### Frontend Optimizations
1. **Nginx Caching**: Static assets ถูก cache 1 ปี
2. **Gzip Compression**: ลด response size ~70%
3. **Multi-stage Build**: Image ขนาดเล็ก (~150MB vs ~1.5GB)

### Infrastructure Optimizations
1. **Rate Limiting**: ป้องกัน API abuse (10 req/s สำหรับ API, 5 req/m สำหรับ login)
2. **Connection Pooling**: PostgreSQL optimized
3. **Health Checks**: Auto-restart unhealthy containers
4. **PostgreSQL Tuning**: Optimized for production workload

---

## 📞 Support

หากพบปัญหา:
1. ตรวจสอบ logs: `docker-compose -f docker-compose.prod.yml logs`
2. ตรวจสอบ health checks
3. Review environment variables
4. เช็ค disk space และ memory

---

**Happy Deploying! 🚀**
