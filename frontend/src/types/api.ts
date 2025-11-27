export interface ApiResponse<T> {
  success: boolean
  message?: string
  data?: T
  error?: {
    code: string
    message: string
  }
}

export interface LoginRequest {
  username: string
  password: string
  hospital_code: string
}

export interface LoginResponse {
  token: string
  expires_at: string
  staff: {
    id: string
    username: string
    hospital: {
      id: string
      code: string
      name_th: string
      name_en: string
    }
  }
}

export interface CreateStaffRequest {
  hospital_code: string
  username: string
  password: string
  first_name?: string
  last_name?: string
  email?: string
  role: string
}

export interface CreateStaffResponse {
  id: string
  username: string
  hospital: {
    id: string
    code: string
    name_th: string
    name_en: string
  }
  created_at: string
}

export interface PatientSearchParams {
  national_id?: string
  passport_id?: string
  first_name?: string
  middle_name?: string
  last_name?: string
  date_of_birth?: string
  phone_number?: string
  email?: string
}

export interface Patient {
  id: string
  patient_hn: string
  national_id?: string
  passport_id?: string
  first_name_th?: string
  middle_name_th?: string
  last_name_th?: string
  first_name_en?: string
  middle_name_en?: string
  last_name_en?: string
  date_of_birth?: string
  gender?: string
  phone_number?: string
  email?: string
}

export interface PatientSearchResponse {
  total: number
  patients: Patient[]
}

export interface HealthCheckResponse {
  status: string
  timestamp: string
}

export interface Hospital {
  id: string
  code: string
  name_th: string
  name_en: string
  is_active: boolean
}
