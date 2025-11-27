import axios, { AxiosError } from 'axios'

export interface ErrorInfo {
  message: string
  code?: string
  statusCode?: number
  isNetworkError: boolean
}

export function parseError(error: unknown): ErrorInfo {
  // Network error (no response from server)
  if (axios.isAxiosError(error)) {
    const axiosError = error as AxiosError<{ error?: { message?: string; code?: string } }>

    // Server returned an error response
    if (axiosError.response) {
      const statusCode = axiosError.response.status
      const data = axiosError.response.data

      // Try to get error message from response
      const message =
        data?.error?.message ||
        axiosError.response.statusText ||
        'Server error occurred'

      return {
        message,
        code: data?.error?.code,
        statusCode,
        isNetworkError: false,
      }
    }

    // Network error (timeout, connection refused, etc.)
    if (axiosError.request) {
      return {
        message:
          'Cannot connect to server. Please check if the backend is running.',
        statusCode: undefined,
        isNetworkError: true,
      }
    }

    // Error in request setup
    return {
      message: axiosError.message || 'Request setup failed',
      isNetworkError: true,
    }
  }

  // Generic error
  if (error instanceof Error) {
    return {
      message: error.message,
      isNetworkError: false,
    }
  }

  return {
    message: 'An unexpected error occurred',
    isNetworkError: false,
  }
}

export function getErrorMessage(error: unknown): string {
  const errorInfo = parseError(error)
  return errorInfo.message
}
