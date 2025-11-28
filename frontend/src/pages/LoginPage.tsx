import { Link } from 'react-router-dom'
import { Home, LogIn } from 'lucide-react'
import { Input } from '@/components/ui/Input'
import { Button } from '@/components/ui/Button'
import { Alert } from '@/components/ui/Alert'
import { Card } from '@/components/ui/Card'
import HospitalSelect from '@/components/ui/HospitalSelect'
import { useLoginForm } from '@/hooks/useLoginForm'

export default function LoginPage() {
  const { formData, loading, error, handleChange, handleSubmit, clearError } =
    useLoginForm()

  return (
    <div className="min-h-screen bg-linear-to-br from-blue-50 to-teal-50 flex items-center justify-center px-4">
      <div className="w-full max-w-md">
        {/* Header */}
        <div className="text-center mb-8">
          <div className="flex justify-center mb-4">
            <Home className="w-12 h-12 text-blue-600" />
          </div>
          <h1 className="text-3xl font-bold text-gray-900 mb-2">
            ระบบค้นหาผู้ป่วย
          </h1>
          <p className="text-gray-600">Hospital Middleware System</p>
        </div>

        {/* Form Card */}
        <Card padding="lg" className="mb-6">
          {error && (
            <Alert
              type="error"
              message={error}
              onClose={clearError}
            />
          )}

          <form onSubmit={handleSubmit} className="space-y-4">
            <HospitalSelect
              value={formData.hospital_code}
              onChange={handleChange}
            />

            <Input
              label="ชื่อผู้ใช้"
              name="username"
              type="text"
              value={formData.username}
              onChange={handleChange}
              placeholder="Username"
              required
            />

            <Input
              label="รหัสผ่าน"
              name="password"
              type="password"
              value={formData.password}
              onChange={handleChange}
              placeholder="••••••••"
              required
            />

            <Button
              type="submit"
              loading={loading}
              className="w-full"
              size="lg"
            >
              <LogIn className="w-4 h-4 mr-2" />
              เข้าสู่ระบบ
            </Button>
          </form>

          <div className="mt-6 text-center">
            <p className="text-gray-600 text-sm">
              ยังไม่มีบัญชี?{' '}
              <Link
                to="/register"
                className="font-medium text-blue-600 hover:text-blue-700"
              >
                ลงทะเบียนที่นี่
              </Link>
            </p>
          </div>
        </Card>

        {/* Footer */}
        <div className="text-center text-sm text-gray-500">
          <p>© 2025 Hospital Middleware System</p>
        </div>
      </div>
    </div>
  )
}
