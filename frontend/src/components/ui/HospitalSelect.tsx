import { useEffect, useState } from 'react'
import { apiService } from '@/services/api'
import type { Hospital } from '@/types'

interface HospitalSelectProps {
  value: string
  onChange: (e: React.ChangeEvent<HTMLSelectElement>) => void
}

export default function HospitalSelect({ value, onChange }: HospitalSelectProps) {
  const [hospitals, setHospitals] = useState<Hospital[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const fetchHospitals = async () => {
      try {
        setLoading(true)
        const response = await apiService.listHospitals()
        if (response.success && response.data) {
          setHospitals(response.data)
        } else {
          setError(response.error?.message || 'Failed to load hospitals')
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load hospitals')
      } finally {
        setLoading(false)
      }
    }

    fetchHospitals()
  }, [])

  return (
    <div>
      <label
        htmlFor="hospital_code"
        className="block text-sm font-medium text-gray-700 mb-1"
      >
        เลือกโรงพยาบาล
      </label>
      <select
        id="hospital_code"
        name="hospital_code"
        value={value}
        onChange={onChange}
        disabled={loading}
        required
        className="w-full px-4 py-2.5 rounded-lg border border-gray-300 focus:border-blue-600 focus:ring-2 focus:ring-blue-600 focus:ring-opacity-20 focus:outline-none disabled:bg-gray-100 disabled:cursor-not-allowed"
      >
        <option value="">
          {loading ? '-- กำลังโหลดข้อมูล --' : error ? '-- ข้อมูลไม่พร้อม --' : '-- เลือกโรงพยาบาล --'}
        </option>
        {hospitals.map((hospital) => (
          <option key={hospital.id} value={hospital.code}>
            {hospital.name_th} ({hospital.code})
          </option>
        ))}
      </select>
      {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
    </div>
  )
}
