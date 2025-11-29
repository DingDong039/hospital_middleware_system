import { useState } from 'react'
import { Search as SearchIcon, Filter } from 'lucide-react'
import { Input } from '@/components/ui/Input'
import { Button } from '@/components/ui/Button'
import { Alert } from '@/components/ui/Alert'
import { Card } from '@/components/ui/Card'
import { apiService } from '@/services/api'
import { getErrorMessage } from '@/utils/errorHandler'

interface Patient {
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

interface SearchCriteria {
  national_id: string
  passport_id: string
  first_name: string
  middle_name: string
  last_name: string
  date_of_birth: string
  phone_number: string
  email: string
}

export default function SearchPage() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [patients, setPatients] = useState<Patient[]>([])
  const [searched, setSearched] = useState(false)
  const [expandFilters, setExpandFilters] = useState(false)
  const [criteria, setCriteria] = useState<SearchCriteria>({
    national_id: '',
    passport_id: '',
    first_name: '',
    middle_name: '',
    last_name: '',
    date_of_birth: '',
    phone_number: '',
    email: '',
  })

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target
    setCriteria((prev) => ({ ...prev, [name]: value }))
  }

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setLoading(true)

    try {
      // Build search params, excluding empty values
      const params = Object.entries(criteria)
        .filter(([, value]) => value.trim() !== '')
        .reduce((acc, [key, value]) => ({ ...acc, [key]: value }), {})

      if (Object.keys(params).length === 0) {
        setError('กรุณาระบุเกณฑ์การค้นหาอย่างน้อยหนึ่งรายการ')
        setLoading(false)
        return
      }

      const response = await apiService.searchPatients(params)

      if (!response.success) {
        setError(response.error?.message || 'Search failed')
        return
      }

      setPatients(response.data?.patients || [])
      setSearched(true)
    } catch (err: unknown) {
      setError(getErrorMessage(err))
    } finally {
      setLoading(false)
    }
  }

  const handleReset = () => {
    setCriteria({
      national_id: '',
      passport_id: '',
      first_name: '',
      middle_name: '',
      last_name: '',
      date_of_birth: '',
      phone_number: '',
      email: '',
    })
    setPatients([])
    setSearched(false)
    setError(null)
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-3xl font-bold text-gray-900 mb-2">
          ค้นหาผู้ป่วย
        </h1>
        <p className="text-gray-600">
          ค้นหาข้อมูลผู้ป่วยจากระบบ HIS
        </p>
      </div>

      {/* Search Form */}
      <Card padding="lg">
        <form onSubmit={handleSearch} className="space-y-4">
          {error && (
            <Alert
              type="error"
              message={error}
              onClose={() => setError(null)}
            />
          )}

          {/* Basic Search */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <Input
              label="เลขบัตรประชาชน"
              name="national_id"
              type="text"
              value={criteria.national_id}
              onChange={handleChange}
              placeholder="1234567890123"
            />

            <Input
              label="เลขหนังสือเดินทาง"
              name="passport_id"
              type="text"
              value={criteria.passport_id}
              onChange={handleChange}
              placeholder="AA1234567"
            />
          </div>

          {/* Expandable Filters */}
          <button
            type="button"
            onClick={() => setExpandFilters(!expandFilters)}
            className="flex items-center text-blue-600 hover:text-blue-700 font-medium cursor-pointer"
          >
            <Filter className="w-4 h-4 mr-2" />
            {expandFilters ? 'ซ่อนตัวกรองเพิ่มเติม' : 'แสดงตัวกรองเพิ่มเติม'}
          </button>

          {expandFilters && (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2 border-t">
              <Input
                label="ชื่อ (ไทย)"
                name="first_name"
                type="text"
                value={criteria.first_name}
                onChange={handleChange}
                placeholder="ชื่อ"
              />

              <Input
                label="ชื่อกลาง (ไทย)"
                name="middle_name"
                type="text"
                value={criteria.middle_name}
                onChange={handleChange}
                placeholder="สกุล"
              />

              <Input
                label="นามสกุล (ไทย)"
                name="last_name"
                type="text"
                value={criteria.last_name}
                onChange={handleChange}
                placeholder="นามสกุล"
              />

              <Input
                label="วันเกิด"
                name="date_of_birth"
                type="date"
                value={criteria.date_of_birth}
                onChange={handleChange}
              />

              <Input
                label="เบอร์โทรศัพท์"
                name="phone_number"
                type="tel"
                value={criteria.phone_number}
                onChange={handleChange}
                placeholder="e.g. 02xxxxxxxx"
              />

              <Input
                label="อีเมล"
                name="email"
                type="email"
                value={criteria.email}
                onChange={handleChange}
                placeholder="e.g. email@example.com"
              />
            </div>
          )}

          {/* Action Buttons */}
          <div className="flex gap-3 justify-end pt-4 border-t">
            <Button
              type="button"
              variant="outline"
              onClick={handleReset}
              disabled={loading}
            >
              รีเซ็ต
            </Button>

            <Button
              type="submit"
              loading={loading}
            >
              <SearchIcon className="w-4 h-4 mr-2" />
              ค้นหา
            </Button>
          </div>
        </form>
      </Card>

      {/* Results */}
      {searched && (
        <div>
          <h2 className="text-xl font-bold text-gray-900 mb-4">
            ผลการค้นหา ({patients.length} รายการ)
          </h2>

          {patients.length === 0 ? (
            <Card padding="lg" className="text-center">
              <p className="text-gray-500">ไม่พบผู้ป่วยที่ตรงกับเกณฑ์การค้นหา</p>
            </Card>
          ) : (
            <div className="grid gap-4">
              {patients.map((patient) => (
                <Card key={patient.id} padding="md">
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    {/* Left Column */}
                    <div>
                      <p className="text-xs text-gray-500 uppercase mb-1">
                        เลขที่ HN
                      </p>
                      <p className="font-bold text-lg text-gray-900">
                        {patient.patient_hn}
                      </p>
                    </div>

                    {/* Middle Column */}
                    <div>
                      <p className="text-xs text-gray-500 uppercase mb-1">
                        ชื่อ
                      </p>
                      <p className="font-medium text-gray-900">
                        {patient.first_name_th} {patient.last_name_th}
                      </p>
                      {patient.first_name_en && (
                        <p className="text-sm text-gray-600">
                          {patient.first_name_en} {patient.last_name_en}
                        </p>
                      )}
                    </div>

                    {/* Right Column */}
                    <div>
                      <div className="space-y-1 text-sm">
                        {patient.national_id && (
                          <p className="text-gray-600">
                            <span className="text-gray-500">บัตรประชาชน:</span>{' '}
                            {patient.national_id}
                          </p>
                        )}
                        {patient.phone_number && (
                          <p className="text-gray-600">
                            <span className="text-gray-500">โทร:</span>{' '}
                            {patient.phone_number}
                          </p>
                        )}
                        {patient.date_of_birth && (
                          <p className="text-gray-600">
                            <span className="text-gray-500">วันเกิด:</span>{' '}
                            {new Date(patient.date_of_birth).toLocaleDateString('th-TH')}
                          </p>
                        )}
                      </div>
                    </div>
                  </div>
                </Card>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
