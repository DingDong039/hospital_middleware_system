# Database Schema - ER Diagram

## Overview

Hospital Middleware Database ประกอบด้วย 3 tables หลัก:
1. **hospitals** - ข้อมูลโรงพยาบาล
2. **staff** - ข้อมูลพนักงาน (ผูกกับ hospital)
3. **patients** - ข้อมูลผู้ป่วย (ผูกกับ hospital)

## ER Diagram (Text-based)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              HOSPITALS                                       │
├─────────────────────────────────────────────────────────────────────────────┤
│ PK │ id            │ UUID         │ PRIMARY KEY, DEFAULT uuid_generate_v4() │
│    │ code          │ VARCHAR(20)  │ UNIQUE NOT NULL                         │
│    │ name_th       │ VARCHAR(255) │ NOT NULL                                │
│    │ name_en       │ VARCHAR(255) │ NOT NULL                                │
│    │ api_endpoint  │ VARCHAR(500) │ External HIS API URL                    │
│    │ is_active     │ BOOLEAN      │ DEFAULT true                            │
│    │ created_at    │ TIMESTAMP    │ DEFAULT NOW()                           │
│    │ updated_at    │ TIMESTAMP    │ DEFAULT NOW()                           │
└───────────────────────────┬─────────────────────────────────────────────────┘
                            │
                            │ 1
                            │
                            │
              ┌─────────────┴─────────────┐
              │                           │
              │ N                         │ N
              ▼                           ▼
┌─────────────────────────────┐   ┌─────────────────────────────────────────────┐
│          STAFF              │   │                  PATIENTS                    │
├─────────────────────────────┤   ├─────────────────────────────────────────────┤
│ PK │ id           │ UUID    │   │ PK │ id             │ UUID                   │
│ FK │ hospital_id  │ UUID    │───│ FK │ hospital_id    │ UUID                   │
│    │ username     │ VARCHAR │   │    │ patient_hn     │ VARCHAR(50)            │
│    │ password_hash│ VARCHAR │   │    │ national_id    │ VARCHAR(13)            │
│    │ first_name   │ VARCHAR │   │    │ passport_id    │ VARCHAR(50)            │
│    │ last_name    │ VARCHAR │   │    │ first_name_th  │ VARCHAR(100)           │
│    │ email        │ VARCHAR │   │    │ middle_name_th │ VARCHAR(100)           │
│    │ role         │ VARCHAR │   │    │ last_name_th   │ VARCHAR(100)           │
│    │ is_active    │ BOOLEAN │   │    │ first_name_en  │ VARCHAR(100)           │
│    │ last_login_at│TIMESTAMP│   │    │ middle_name_en │ VARCHAR(100)           │
│    │ created_at   │TIMESTAMP│   │    │ last_name_en   │ VARCHAR(100)           │
│    │ updated_at   │TIMESTAMP│   │    │ date_of_birth  │ DATE                   │
└─────────────────────────────┘   │    │ gender         │ CHAR(1) [M/F]          │
                                  │    │ phone_number   │ VARCHAR(20)            │
                                  │    │ email          │ VARCHAR(255)           │
                                  │    │ created_at     │ TIMESTAMP              │
                                  │    │ updated_at     │ TIMESTAMP              │
                                  │    │ synced_at      │ TIMESTAMP              │
                                  └─────────────────────────────────────────────┘
```

## Relationships

| From | To | Type | Description |
|------|----|------|-------------|
| staff.hospital_id | hospitals.id | N:1 | Staff สังกัด 1 hospital |
| patients.hospital_id | hospitals.id | N:1 | Patient อยู่ใน 1 hospital |

## Key Constraints

### UNIQUE Constraints
```sql
-- hospitals
UNIQUE (code)

-- staff
UNIQUE (username)

-- patients
UNIQUE (hospital_id, patient_hn)  -- HN unique per hospital
```

### Foreign Keys
```sql
-- staff
FOREIGN KEY (hospital_id) REFERENCES hospitals(id) ON DELETE CASCADE

-- patients
FOREIGN KEY (hospital_id) REFERENCES hospitals(id) ON DELETE CASCADE
```

### Check Constraints
```sql
-- patients
CHECK (gender IN ('M', 'F'))
```

## Indexes

```sql
-- staff
CREATE INDEX idx_staff_hospital ON staff(hospital_id);
CREATE INDEX idx_staff_username ON staff(username);

-- patients
CREATE INDEX idx_patients_hospital ON patients(hospital_id);
CREATE INDEX idx_patients_national_id ON patients(hospital_id, national_id);
CREATE INDEX idx_patients_passport ON patients(hospital_id, passport_id);
CREATE INDEX idx_patients_phone ON patients(hospital_id, phone_number);
CREATE INDEX idx_patients_name_th ON patients(hospital_id, first_name_th, last_name_th);
CREATE INDEX idx_patients_name_en ON patients(hospital_id, first_name_en, last_name_en);
```

## Mermaid ER Diagram

```mermaid
erDiagram
    HOSPITALS ||--o{ STAFF : "has"
    HOSPITALS ||--o{ PATIENTS : "has"
    
    HOSPITALS {
        uuid id PK
        varchar code UK
        varchar name_th
        varchar name_en
        varchar api_endpoint
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }
    
    STAFF {
        uuid id PK
        uuid hospital_id FK
        varchar username UK
        varchar password_hash
        varchar first_name
        varchar last_name
        varchar email
        varchar role
        boolean is_active
        timestamp last_login_at
        timestamp created_at
        timestamp updated_at
    }
    
    PATIENTS {
        uuid id PK
        uuid hospital_id FK
        varchar patient_hn
        varchar national_id
        varchar passport_id
        varchar first_name_th
        varchar middle_name_th
        varchar last_name_th
        varchar first_name_en
        varchar middle_name_en
        varchar last_name_en
        date date_of_birth
        char gender
        varchar phone_number
        varchar email
        timestamp created_at
        timestamp updated_at
        timestamp synced_at
    }
```

## Business Rules

### Staff Access Control
- Staff สามารถค้นหา patients ได้เฉพาะใน hospital เดียวกันเท่านั้น
- Filter โดยใช้ `hospital_id` จาก JWT token

### Patient Data Source
1. **Local Database**: ข้อมูลที่ cache ไว้
2. **External HIS API**: ค้นหาเมื่อไม่พบใน local และมี national_id/passport_id
3. ข้อมูลจาก HIS จะถูก upsert ลง local database

### Data Synchronization
- `synced_at` แสดงเวลาล่าสุดที่ sync จาก HIS
- ใช้สำหรับ cache invalidation ในอนาคต

## Sample Data

### hospitals
```sql
INSERT INTO hospitals (code, name_th, name_en, api_endpoint) VALUES
('HOSP_A', 'โรงพยาบาล A', 'Hospital A', 'https://hospital-a.api.co.th'),
('HOSP_B', 'โรงพยาบาล B', 'Hospital B', 'https://hospital-b.api.co.th'),
('HOSP_C', 'โรงพยาบาล C', 'Hospital C', 'https://hospital-c.api.co.th');
```

### staff
```sql
-- Password: Test@1234 (bcrypt hashed)
INSERT INTO staff (hospital_id, username, password_hash, first_name, last_name) VALUES
((SELECT id FROM hospitals WHERE code = 'HOSP_A'), 
 'admin.a', 
 '$2a$10$...', 
 'Admin', 
 'Hospital A');
```

### patients (sample)
```sql
INSERT INTO patients (
    hospital_id, patient_hn, national_id, 
    first_name_th, last_name_th, 
    first_name_en, last_name_en,
    date_of_birth, gender, phone_number
) VALUES (
    (SELECT id FROM hospitals WHERE code = 'HOSP_A'),
    'HN001234',
    '1234567890123',
    'สมชาย',
    'ใจดี',
    'Somchai',
    'Jaidee',
    '1990-01-15',
    'M',
    '0812345678'
);
```
