# Phase 2: Database Schema Design

## 🎯 Goal
ออกแบบ Database Schema สำหรับ Hospital, Staff, และ Patient

## 📊 ER Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         HOSPITALS                                │
├─────────────────────────────────────────────────────────────────┤
│ PK │ id              │ UUID                                     │
│    │ code            │ VARCHAR(20) UNIQUE NOT NULL              │
│    │ name_th         │ VARCHAR(255) NOT NULL                    │
│    │ name_en         │ VARCHAR(255) NOT NULL                    │
│    │ api_endpoint    │ VARCHAR(500)                             │
│    │ is_active       │ BOOLEAN DEFAULT true                     │
│    │ created_at      │ TIMESTAMP DEFAULT NOW()                  │
│    │ updated_at      │ TIMESTAMP DEFAULT NOW()                  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              │ 1:N
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                           STAFF                                  │
├─────────────────────────────────────────────────────────────────┤
│ PK │ id              │ UUID                                     │
│ FK │ hospital_id     │ UUID NOT NULL → hospitals.id             │
│    │ username        │ VARCHAR(100) UNIQUE NOT NULL             │
│    │ password_hash   │ VARCHAR(255) NOT NULL                    │
│    │ first_name      │ VARCHAR(100)                             │
│    │ last_name       │ VARCHAR(100)                             │
│    │ email           │ VARCHAR(255)                             │
│    │ role            │ VARCHAR(50) DEFAULT 'staff'              │
│    │ is_active       │ BOOLEAN DEFAULT true                     │
│    │ last_login_at   │ TIMESTAMP                                │
│    │ created_at      │ TIMESTAMP DEFAULT NOW()                  │
│    │ updated_at      │ TIMESTAMP DEFAULT NOW()                  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              │ Staff can search patients
                              │ in same hospital only
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                          PATIENTS                                │
├─────────────────────────────────────────────────────────────────┤
│ PK │ id              │ UUID                                     │
│ FK │ hospital_id     │ UUID NOT NULL → hospitals.id             │
│    │ patient_hn      │ VARCHAR(50) NOT NULL                     │
│    │ national_id     │ VARCHAR(13)                              │
│    │ passport_id     │ VARCHAR(50)                              │
│    │ first_name_th   │ VARCHAR(100)                             │
│    │ middle_name_th  │ VARCHAR(100)                             │
│    │ last_name_th    │ VARCHAR(100)                             │
│    │ first_name_en   │ VARCHAR(100)                             │
│    │ middle_name_en  │ VARCHAR(100)                             │
│    │ last_name_en    │ VARCHAR(100)                             │
│    │ date_of_birth   │ DATE                                     │
│    │ gender          │ CHAR(1) CHECK (gender IN ('M', 'F'))     │
│    │ phone_number    │ VARCHAR(20)                              │
│    │ email           │ VARCHAR(255)                             │
│    │ created_at      │ TIMESTAMP DEFAULT NOW()                  │
│    │ updated_at      │ TIMESTAMP DEFAULT NOW()                  │
│    │ synced_at       │ TIMESTAMP (last sync from HIS)           │
└─────────────────────────────────────────────────────────────────┘
         │
         │ UNIQUE CONSTRAINT
         ▼
   (hospital_id, patient_hn)  -- HN unique per hospital
   INDEX on (hospital_id, national_id)
   INDEX on (hospital_id, passport_id)
   INDEX on (hospital_id, phone_number)
```

## 📋 Migration Files

### 001_create_hospitals.sql
```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE hospitals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(20) UNIQUE NOT NULL,
    name_th VARCHAR(255) NOT NULL,
    name_en VARCHAR(255) NOT NULL,
    api_endpoint VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Seed data
INSERT INTO hospitals (code, name_th, name_en, api_endpoint) VALUES
('HOSP_A', 'โรงพยาบาล A', 'Hospital A', 'https://hospital-a.api.co.th'),
('HOSP_B', 'โรงพยาบาล B', 'Hospital B', 'https://hospital-b.api.co.th');
```

### 002_create_staff.sql
```sql
CREATE TABLE staff (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hospital_id UUID NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    email VARCHAR(255),
    role VARCHAR(50) DEFAULT 'staff',
    is_active BOOLEAN DEFAULT true,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_staff_hospital ON staff(hospital_id);
CREATE INDEX idx_staff_username ON staff(username);
```

### 003_create_patients.sql
```sql
CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hospital_id UUID NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE,
    patient_hn VARCHAR(50) NOT NULL,
    national_id VARCHAR(13),
    passport_id VARCHAR(50),
    first_name_th VARCHAR(100),
    middle_name_th VARCHAR(100),
    last_name_th VARCHAR(100),
    first_name_en VARCHAR(100),
    middle_name_en VARCHAR(100),
    last_name_en VARCHAR(100),
    date_of_birth DATE,
    gender CHAR(1) CHECK (gender IN ('M', 'F')),
    phone_number VARCHAR(20),
    email VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    synced_at TIMESTAMP,
    
    CONSTRAINT unique_patient_hn_per_hospital UNIQUE (hospital_id, patient_hn)
);

CREATE INDEX idx_patients_hospital ON patients(hospital_id);
CREATE INDEX idx_patients_national_id ON patients(hospital_id, national_id);
CREATE INDEX idx_patients_passport ON patients(hospital_id, passport_id);
CREATE INDEX idx_patients_phone ON patients(hospital_id, phone_number);
CREATE INDEX idx_patients_name_th ON patients(hospital_id, first_name_th, last_name_th);
CREATE INDEX idx_patients_name_en ON patients(hospital_id, first_name_en, last_name_en);
```

## 🤖 AI Prompt

```
สร้าง Database Schema และ Migration files สำหรับ Hospital Middleware:

Tables ที่ต้องการ:
1. hospitals - เก็บข้อมูลโรงพยาบาล
2. staff - เก็บข้อมูล staff (ต้องผูกกับ hospital)
3. patients - เก็บข้อมูลผู้ป่วย (ต้องผูกกับ hospital)

Requirements:
- ใช้ UUID เป็น primary key
- Staff สามารถค้นหาได้เฉพาะผู้ป่วยใน hospital เดียวกัน
- Patient fields ตาม Hospital A API response
- Proper indexes สำหรับ search performance
- Timestamps (created_at, updated_at)

สร้าง Go domain entities ที่สอดคล้องกับ schema นี้
Follow Clean Architecture: domain layer ไม่มี dependencies
```

## ✅ Acceptance Criteria

1. Migration files run สำเร็จ
2. Seed data สำหรับ hospitals
3. Go domain entities ตรงกับ schema
4. Proper constraints และ indexes
