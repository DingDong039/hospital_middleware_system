import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/store/authStore'
import { apiService } from '@/services/api'
import { getErrorMessage } from '@/utils/errorHandler'

interface LoginFormData {
  username: string
  password: string
  hospital_code: string
}

export function useLoginForm() {
  const navigate = useNavigate()
  const { setAuth } = useAuthStore()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [formData, setFormData] = useState<LoginFormData>({
    username: '',
    password: '',
    hospital_code: '',
  })

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target
    setFormData((prev) => ({ ...prev, [name]: value }))
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setLoading(true)

    try {
      const response = await apiService.login(formData)

      console.log(response)
      if (!response.success) {
        setError(response.error?.message || 'Login failed')
        return
      }

      setAuth(response.data!.token, response.data!.staff)
      navigate('/search')
    } catch (err: unknown) {
      const errorMsg = getErrorMessage(err)
      setError(errorMsg)
    } finally {
      setLoading(false)
    }
  }

  const clearError = () => setError(null)

  return {
    formData,
    loading,
    error,
    handleChange,
    handleSubmit,
    clearError,
  }
}
