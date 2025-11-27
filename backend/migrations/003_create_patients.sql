-- 003_create_patients.sql
-- Create patients table

CREATE TABLE IF NOT EXISTS patients (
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

    -- HN is unique per hospital
    CONSTRAINT unique_patient_hn_per_hospital UNIQUE (hospital_id, patient_hn)
);

-- Create indexes for search performance
CREATE INDEX IF NOT EXISTS idx_patients_hospital ON patients(hospital_id);
CREATE INDEX IF NOT EXISTS idx_patients_national_id ON patients(hospital_id, national_id);
CREATE INDEX IF NOT EXISTS idx_patients_passport ON patients(hospital_id, passport_id);
CREATE INDEX IF NOT EXISTS idx_patients_phone ON patients(hospital_id, phone_number);
CREATE INDEX IF NOT EXISTS idx_patients_name_th ON patients(hospital_id, first_name_th, last_name_th);
CREATE INDEX IF NOT EXISTS idx_patients_name_en ON patients(hospital_id, first_name_en, last_name_en);
CREATE INDEX IF NOT EXISTS idx_patients_dob ON patients(hospital_id, date_of_birth);
CREATE INDEX IF NOT EXISTS idx_patients_email ON patients(hospital_id, email);

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS update_patients_updated_at ON patients;
CREATE TRIGGER update_patients_updated_at
    BEFORE UPDATE ON patients
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Insert sample patients for testing
INSERT INTO patients (
    hospital_id,
    patient_hn,
    national_id,
    first_name_th,
    last_name_th,
    first_name_en,
    last_name_en,
    date_of_birth,
    gender,
    phone_number,
    email
) VALUES
(
    (SELECT id FROM hospitals WHERE code = 'HOSP_A'),
    'HN001234',
    '1234567890123',
    'สมชาย',
    'ใจดี',
    'Somchai',
    'Jaidee',
    '1990-01-15',
    'M',
    '0812345678',
    'somchai@example.com'
),
(
    (SELECT id FROM hospitals WHERE code = 'HOSP_A'),
    'HN001235',
    '1234567890124',
    'สมหญิง',
    'รักดี',
    'Somying',
    'Rakdee',
    '1985-06-20',
    'F',
    '0898765432',
    'somying@example.com'
),
(
    (SELECT id FROM hospitals WHERE code = 'HOSP_B'),
    'HN002001',
    '9876543210123',
    'วิชัย',
    'มั่นคง',
    'Wichai',
    'Munkong',
    '1975-12-01',
    'M',
    '0811112222',
    'wichai@example.com'
)
ON CONFLICT (hospital_id, patient_hn) DO NOTHING;
