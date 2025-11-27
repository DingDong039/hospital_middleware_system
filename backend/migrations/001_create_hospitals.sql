-- 001_create_hospitals.sql
-- Create hospitals table

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS hospitals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(20) UNIQUE NOT NULL,
    name_th VARCHAR(255) NOT NULL,
    name_en VARCHAR(255) NOT NULL,
    api_endpoint VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Seed initial hospital data
INSERT INTO hospitals (code, name_th, name_en, api_endpoint) VALUES
    ('HOSP_A', 'โรงพยาบาล A', 'Hospital A', 'https://hospital-a.api.co.th'),
    ('HOSP_B', 'โรงพยาบาล B', 'Hospital B', 'https://hospital-b.api.co.th'),
    ('HOSP_C', 'โรงพยาบาล C', 'Hospital C', 'https://hospital-c.api.co.th')
ON CONFLICT (code) DO NOTHING;

-- Create index
CREATE INDEX IF NOT EXISTS idx_hospitals_code ON hospitals(code);
CREATE INDEX IF NOT EXISTS idx_hospitals_active ON hospitals(is_active);
