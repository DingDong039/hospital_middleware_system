# Entity-Relationship Diagram

## Database Schema Overview

The system uses **PostgreSQL 16** with three main entities:
1. **hospitals** - Hospital registry
2. **staff** - Hospital staff members
3. **patients** - Patient records

---

## ER Diagram

```
┌─────────────────────────────────────────────────┐
│                  HOSPITALS                      │
├─────────────────────────────────────────────────┤
│ PK  id              UUID                        │
│ UK  code            VARCHAR(20)                 │
│     name_th         VARCHAR(255)                │
│     name_en         VARCHAR(255)                │
│     api_endpoint    VARCHAR(500)                │
│     is_active       BOOLEAN                     │
│     created_at      TIMESTAMP                   │
│     updated_at      TIMESTAMP                   │
└─────────────────────────────────────────────────┘
                         │
                         │ 1
                         │
           ┌─────────────┴──────────────┐
           │                            │
           │ N                          │ N
           ▼                            ▼
┌────────────────────────────┐  ┌──────────────────────────────────┐
│         STAFF              │  │           PATIENTS                │
├────────────────────────────┤  ├──────────────────────────────────┤
│ PK  id          UUID       │  │ PK  id              UUID         │
│ FK  hospital_id UUID       │  │ FK  hospital_id     UUID         │
│ UK  username    VARCHAR    │  │     patient_hn      VARCHAR(50)  │
│     password    VARCHAR    │  │     national_id     VARCHAR(13)  │
│     first_name  VARCHAR    │  │     passport_id     VARCHAR(50)  │
│     last_name   VARCHAR    │  │     first_name_th   VARCHAR(100) │
│     email       VARCHAR    │  │     middle_name_th  VARCHAR(100) │
│     role        VARCHAR    │  │     last_name_th    VARCHAR(100) │
│     is_active   BOOLEAN    │  │     first_name_en   VARCHAR(100) │
│     last_login  TIMESTAMP  │  │     middle_name_en  VARCHAR(100) │
│     created_at  TIMESTAMP  │  │     last_name_en    VARCHAR(100) │
│     updated_at  TIMESTAMP  │  │     date_of_birth   DATE         │
└────────────────────────────┘  │     gender          CHAR(1)      │
                                 │     phone_number    VARCHAR(20)  │
                                 │     email           VARCHAR(255) │
                                 │     created_at      TIMESTAMP    │
                                 │     updated_at      TIMESTAMP    │
                                 │     synced_at       TIMESTAMP    │
                                 └──────────────────────────────────┘
```

**Relationships:**
- `hospitals` **1:N** `staff` (One hospital has many staff members)
- `hospitals` **1:N** `patients` (One hospital has many patients)

---

## Table Specifications

### 1. hospitals

**Purpose:** Store hospital registry and configuration

| Column | Type | Null | Default | Description |
|--------|------|------|---------|-------------|
| `id` | UUID | NO | `uuid_generate_v4()` | Primary key |
| `code` | VARCHAR(20) | NO | - | Unique hospital code (e.g., HOSP_A) |
| `name_th` | VARCHAR(255) | NO | - | Thai hospital name |
| `name_en` | VARCHAR(255) | NO | - | English hospital name |
| `api_endpoint` | VARCHAR(500) | YES | NULL | External HIS API endpoint |
| `is_active` | BOOLEAN | NO | true | Active status |
| `created_at` | TIMESTAMP | NO | `NOW()` | Creation timestamp |
| `updated_at` | TIMESTAMP | NO | `NOW()` | Last update timestamp |

**Constraints:**
- `PRIMARY KEY (id)`
- `UNIQUE (code)`

**Indexes:**
- `idx_hospitals_code` on `(code)`
- `idx_hospitals_active` on `(is_active)`

**Sample Data:**
```sql
INSERT INTO hospitals (code, name_th, name_en, api_endpoint) VALUES
    ('HOSP_A', 'โรงพยาบาล A', 'Hospital A', 'https://hospital-a.api.co.th'),
    ('HOSP_B', 'โรงพยาบาล B', 'Hospital B', 'https://hospital-b.api.co.th'),
    ('HOSP_C', 'โรงพยาบาล C', 'Hospital C', 'https://hospital-c.api.co.th');
```

---

### 2. staff

**Purpose:** Store hospital staff members and their credentials

| Column | Type | Null | Default | Description |
|--------|------|------|---------|-------------|
| `id` | UUID | NO | `uuid_generate_v4()` | Primary key |
| `hospital_id` | UUID | NO | - | Foreign key to hospitals.id |
| `username` | VARCHAR(100) | NO | - | Unique username for login |
| `password_hash` | VARCHAR(255) | NO | - | Bcrypt hashed password |
| `first_name` | VARCHAR(100) | YES | NULL | First name |
| `last_name` | VARCHAR(100) | YES | NULL | Last name |
| `email` | VARCHAR(255) | YES | NULL | Email address |
| `role` | VARCHAR(50) | NO | 'staff' | Role (staff/admin/doctor) |
| `is_active` | BOOLEAN | NO | true | Active status |
| `last_login_at` | TIMESTAMP | YES | NULL | Last login timestamp |
| `created_at` | TIMESTAMP | NO | `NOW()` | Creation timestamp |
| `updated_at` | TIMESTAMP | NO | `NOW()` | Auto-updated by trigger |

**Constraints:**
- `PRIMARY KEY (id)`
- `FOREIGN KEY (hospital_id) REFERENCES hospitals(id) ON DELETE CASCADE`
- `UNIQUE (username)`

**Indexes:**
- `idx_staff_hospital` on `(hospital_id)`
- `idx_staff_username` on `(username)`
- `idx_staff_active` on `(is_active)`

**Triggers:**
- `update_staff_updated_at` - Auto-update `updated_at` on row update

**Security:**
- Passwords are hashed using **bcrypt** with cost factor 10
- `password_hash` is never returned in API responses (JSON tag: `json:"-"`)

---

### 3. patients

**Purpose:** Store patient demographic and contact information

| Column | Type | Null | Default | Description |
|--------|------|------|---------|-------------|
| `id` | UUID | NO | `uuid_generate_v4()` | Primary key |
| `hospital_id` | UUID | NO | - | Foreign key to hospitals.id |
| `patient_hn` | VARCHAR(50) | NO | - | Hospital Number (HN) |
| `national_id` | VARCHAR(13) | YES | NULL | Thai national ID (13 digits) |
| `passport_id` | VARCHAR(50) | YES | NULL | Passport number |
| `first_name_th` | VARCHAR(100) | YES | NULL | Thai first name |
| `middle_name_th` | VARCHAR(100) | YES | NULL | Thai middle name |
| `last_name_th` | VARCHAR(100) | YES | NULL | Thai last name |
| `first_name_en` | VARCHAR(100) | YES | NULL | English first name |
| `middle_name_en` | VARCHAR(100) | YES | NULL | English middle name |
| `last_name_en` | VARCHAR(100) | YES | NULL | English last name |
| `date_of_birth` | DATE | YES | NULL | Date of birth |
| `gender` | CHAR(1) | YES | NULL | Gender (M/F) |
| `phone_number` | VARCHAR(20) | YES | NULL | Phone number |
| `email` | VARCHAR(255) | YES | NULL | Email address |
| `created_at` | TIMESTAMP | NO | `NOW()` | Creation timestamp |
| `updated_at` | TIMESTAMP | NO | `NOW()` | Auto-updated by trigger |
| `synced_at` | TIMESTAMP | YES | NULL | Last sync from external HIS |

**Constraints:**
- `PRIMARY KEY (id)`
- `FOREIGN KEY (hospital_id) REFERENCES hospitals(id) ON DELETE CASCADE`
- `UNIQUE (hospital_id, patient_hn)` - HN is unique per hospital
- `CHECK (gender IN ('M', 'F'))`

**Indexes (Optimized for Search):**
- `idx_patients_hospital` on `(hospital_id)`
- `idx_patients_national_id` on `(hospital_id, national_id)`
- `idx_patients_passport` on `(hospital_id, passport_id)`
- `idx_patients_phone` on `(hospital_id, phone_number)`
- `idx_patients_name_th` on `(hospital_id, first_name_th, last_name_th)`
- `idx_patients_name_en` on `(hospital_id, first_name_en, last_name_en)`
- `idx_patients_dob` on `(hospital_id, date_of_birth)`
- `idx_patients_email` on `(hospital_id, email)`

**Triggers:**
- `update_patients_updated_at` - Auto-update `updated_at` on row update

**Sample Data:**
```sql
INSERT INTO patients (
    hospital_id, patient_hn, national_id,
    first_name_th, last_name_th,
    first_name_en, last_name_en,
    date_of_birth, gender, phone_number, email
) VALUES
(
    (SELECT id FROM hospitals WHERE code = 'HOSP_A'),
    'HN001234', '1234567890123',
    'สมชาย', 'ใจดี',
    'Somchai', 'Jaidee',
    '1990-01-15', 'M', '0812345678', 'somchai@example.com'
);
```

---

## Database Functions & Triggers

### 1. Auto-Update Timestamp Function

```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';
```

**Purpose:** Automatically update `updated_at` column on row modification

**Applied to:**
- `staff` table
- `patients` table

---

## Relationships Detail

### hospitals → staff (1:N)

**Foreign Key:** `staff.hospital_id → hospitals.id`

**Delete Behavior:** `ON DELETE CASCADE`
- When a hospital is deleted, all associated staff are deleted

**Business Rules:**
- Each staff member belongs to exactly one hospital
- A hospital can have zero or more staff members
- Staff username is globally unique (not per hospital)

---

### hospitals → patients (1:N)

**Foreign Key:** `patients.hospital_id → hospitals.id`

**Delete Behavior:** `ON DELETE CASCADE`
- When a hospital is deleted, all associated patients are deleted

**Business Rules:**
- Each patient belongs to exactly one hospital in the local database
- A hospital can have zero or more patients
- Patient HN (Hospital Number) is unique **per hospital**
- Same person may have different HN in different hospitals

---

## Data Integrity

### Referential Integrity

All foreign keys use `ON DELETE CASCADE`:
```sql
FOREIGN KEY (hospital_id) REFERENCES hospitals(id) ON DELETE CASCADE
```

### Data Validation

#### Staff
- Username: Min 3 characters, unique
- Password: Min 6 characters, bcrypt hashed
- Role: Must be one of: `staff`, `admin`, `doctor`

#### Patients
- National ID: Optional, 13 digits (Thai format)
- Passport ID: Optional, alphanumeric
- Gender: Must be 'M' or 'F'
- Patient HN: Required, unique per hospital

---

## Indexing Strategy

### Performance Optimization

**Staff Table:**
- `username` index: Fast login lookup
- `hospital_id` index: Efficient filtering by hospital

**Patients Table:**
- Composite indexes with `hospital_id` prefix
- Support for common search patterns:
  - Search by national ID
  - Search by passport
  - Search by name (Thai/English)
  - Search by phone/email
  - Search by date of birth

**Query Performance:**
```sql
-- Optimized by idx_patients_national_id
SELECT * FROM patients
WHERE hospital_id = ? AND national_id = ?;

-- Optimized by idx_patients_name_th
SELECT * FROM patients
WHERE hospital_id = ?
  AND first_name_th ILIKE ?
  AND last_name_th ILIKE ?;
```

---

## Migration Files

### Execution Order

Migrations run automatically on container startup via `docker-entrypoint-initdb.d`:

1. **001_create_hospitals.sql**
   - Create UUID extension
   - Create hospitals table
   - Seed initial data (3 hospitals)
   - Create indexes

2. **002_create_staff.sql**
   - Create staff table
   - Create indexes
   - Create `update_updated_at_column()` function
   - Create trigger for auto-update

3. **003_create_patients.sql**
   - Create patients table
   - Create indexes (8 composite indexes)
   - Create trigger for auto-update
   - Seed sample data (3 patients)

---

## Database Statistics

### Table Sizes (Production Estimates)

| Table | Rows | Avg Row Size | Estimated Size |
|-------|------|--------------|----------------|
| hospitals | 10-100 | ~200 bytes | < 1 MB |
| staff | 1,000-10,000 | ~300 bytes | 1-10 MB |
| patients | 100,000-1,000,000 | ~500 bytes | 50-500 MB |

### Index Overhead

Each index adds approximately **20-30%** to table size.

---

## Query Examples

### 1. Find all staff in a hospital

```sql
SELECT s.*, h.name_en AS hospital_name
FROM staff s
JOIN hospitals h ON s.hospital_id = h.id
WHERE h.code = 'HOSP_A'
  AND s.is_active = true;
```

### 2. Search patients by national ID

```sql
SELECT *
FROM patients
WHERE hospital_id = ?
  AND national_id = '1234567890123';
```

### 3. Search patients by name (case-insensitive)

```sql
SELECT *
FROM patients
WHERE hospital_id = ?
  AND (
    first_name_th ILIKE '%สมชาย%'
    OR first_name_en ILIKE '%somchai%'
  );
```

### 4. Count patients per hospital

```sql
SELECT
  h.code,
  h.name_en,
  COUNT(p.id) AS patient_count
FROM hospitals h
LEFT JOIN patients p ON h.id = p.hospital_id
GROUP BY h.id, h.code, h.name_en
ORDER BY patient_count DESC;
```

### 5. Find recently synced patients

```sql
SELECT *
FROM patients
WHERE hospital_id = ?
  AND synced_at IS NOT NULL
  AND synced_at > NOW() - INTERVAL '1 day'
ORDER BY synced_at DESC;
```

---

## Backup & Restore

### Backup

```bash
# Full database backup
docker exec agnos-postgres pg_dump \
  -U agnos_hms \
  -d hospital_middleware \
  > backup_$(date +%Y%m%d_%H%M%S).sql

# Schema only
docker exec agnos-postgres pg_dump \
  -U agnos_hms \
  -d hospital_middleware \
  --schema-only \
  > schema.sql

# Data only
docker exec agnos-postgres pg_dump \
  -U agnos_hms \
  -d hospital_middleware \
  --data-only \
  > data.sql
```

### Restore

```bash
# Restore from backup
docker exec -i agnos-postgres psql \
  -U agnos_hms \
  -d hospital_middleware \
  < backup.sql
```

---

## Database Tuning (Production)

### PostgreSQL Configuration

Applied in `docker-compose.prod.yml`:

```yaml
command:
  - "postgres"
  - "-c" "max_connections=200"
  - "-c" "shared_buffers=256MB"
  - "-c" "effective_cache_size=1GB"
  - "-c" "work_mem=1310kB"
  - "-c" "maintenance_work_mem=64MB"
```

**Optimized for:**
- 200 concurrent connections
- 4GB RAM allocation
- Read-heavy workload (patient search)

---

## Future Schema Enhancements

### Planned Features

1. **Audit Logging**
   ```sql
   CREATE TABLE audit_logs (
       id UUID PRIMARY KEY,
       user_id UUID,
       action VARCHAR(50),
       table_name VARCHAR(50),
       record_id UUID,
       changes JSONB,
       created_at TIMESTAMP
   );
   ```

2. **Patient Visits**
   ```sql
   CREATE TABLE visits (
       id UUID PRIMARY KEY,
       patient_id UUID,
       visit_date TIMESTAMP,
       department VARCHAR(100),
       diagnosis TEXT,
       created_at TIMESTAMP
   );
   ```

3. **Appointments**
   ```sql
   CREATE TABLE appointments (
       id UUID PRIMARY KEY,
       patient_id UUID,
       staff_id UUID,
       appointment_date TIMESTAMP,
       status VARCHAR(20),
       notes TEXT
   );
   ```

---

## Tools & Extensions

### Installed Extensions

- `uuid-ossp` - UUID generation functions

### Recommended Tools

- **pgAdmin** - GUI database management
- **DBeaver** - Universal database tool
- **pg_stat_statements** - Query performance monitoring

---

## References

- PostgreSQL Documentation: https://www.postgresql.org/docs/16/
- UUID Extension: https://www.postgresql.org/docs/16/uuid-ossp.html
- Indexing Strategies: https://www.postgresql.org/docs/16/indexes.html
