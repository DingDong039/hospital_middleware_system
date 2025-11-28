import axios, { AxiosInstance, AxiosError } from 'axios'
import { useAuthStore } from '@/store/authStore'
import type {
  ApiResponse,
  LoginRequest,
  LoginResponse,
  CreateStaffRequest,
  CreateStaffResponse,
  PatientSearchParams,
  PatientSearchResponse,
  HealthCheckResponse,
  Hospital,
} from '@/types'

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api/v1'

class ApiService {
  private client: AxiosInstance

  constructor() {
    this.client = axios.create({
      baseURL: API_BASE_URL,
      headers: {
        'Content-Type': 'application/json',
      },
    })

    // Add request interceptor to include auth token
    this.client.interceptors.request.use((config) => {
      const { token } = useAuthStore.getState()
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    })

    // Add response interceptor for error handling
    this.client.interceptors.response.use(
      (response) => response,
      (error: AxiosError<ApiResponse<unknown>>) => {
        if (error.response?.status === 401) {
          // Token expired or invalid
          useAuthStore.getState().clearAuth()
        }
        return Promise.reject(error)
      }
    )
  }

  async login(data: LoginRequest): Promise<ApiResponse<LoginResponse>> {
    const response = await this.client.post('/staff/login', data)
    return response.data
  }

  async createStaff(
    data: CreateStaffRequest
  ): Promise<ApiResponse<CreateStaffResponse>> {
    try {
      const response = await this.client.post('/staff/create', data)
      return response.data
    } catch (error) {
      if (error instanceof AxiosError && error.response?.data) {
        // Return the API error response structure
        return error.response.data
      }
      throw error
    }
  }

  async searchPatients(
    params: PatientSearchParams
  ): Promise<ApiResponse<PatientSearchResponse>> {
    const response = await this.client.get('/patient/search', { params })
    return response.data
  }

  async getHealth(): Promise<ApiResponse<HealthCheckResponse>> {
    const response = await this.client.get('/health')
    return response.data
  }

  async listHospitals(): Promise<ApiResponse<Hospital[]>> {
    const response = await this.client.get('/hospital/list')
    return response.data
  }
}

export const apiService = new ApiService()
