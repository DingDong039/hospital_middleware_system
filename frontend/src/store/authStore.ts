import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export interface Staff {
  id: string
  username: string
  hospital: {
    id: string
    code: string
    name_th: string
    name_en: string
  }
}

export interface AuthState {
  token: string | null
  staff: Staff | null
  isAuthenticated: boolean
  setAuth: (token: string, staff: Staff) => void
  clearAuth: () => void
  setToken: (token: string) => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      staff: null,
      isAuthenticated: false,
      setAuth: (token: string, staff: Staff) => {
        set({ token, staff, isAuthenticated: true })
      },
      clearAuth: () => {
        set({ token: null, staff: null, isAuthenticated: false })
      },
      setToken: (token: string) => {
        set({ token })
      },
    }),
    {
      name: 'auth-storage',
    }
  )
)
