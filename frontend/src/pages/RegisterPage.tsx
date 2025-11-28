import { useState } from "react";
import { useNavigate, Link } from "react-router-dom";
import { Home, UserPlus } from "lucide-react";
import { Input } from "@/components/ui/Input";
import { Button } from "@/components/ui/Button";
import { Alert } from "@/components/ui/Alert";
import { Card } from "@/components/ui/Card";
import HospitalSelect from "@/components/ui/HospitalSelect";
import { apiService } from "@/services/api";
import { getErrorMessage } from "@/utils/errorHandler";

const ROLES = [
  { value: "staff", label: "Staff" },
  { value: "admin", label: "Admin" },
  { value: "doctor", label: "Doctor" },
];

interface FormData {
  hospital_code: string;
  username: string;
  password: string;
  confirm_password: string;
  first_name: string;
  last_name: string;
  email: string;
  role: string;
}

export default function RegisterPage() {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const [formData, setFormData] = useState<FormData>({
    hospital_code: "",
    username: "",
    password: "",
    confirm_password: "",
    first_name: "",
    last_name: "",
    email: "",
    role: "staff",
  });

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const validateForm = (): boolean => {
    if (!formData.hospital_code) {
      setError("กรุณาเลือกโรงพยาบาล");
      return false;
    }
    if (!formData.username || formData.username.length < 3) {
      setError("ชื่อผู้ใช้ต้องมีอย่างน้อย 3 ตัวอักษร");
      return false;
    }
    if (!formData.password || formData.password.length < 6) {
      setError("รหัสผ่านต้องมีอย่างน้อย 6 ตัวอักษร");
      return false;
    }
    if (formData.password !== formData.confirm_password) {
      setError("รหัสผ่านไม่ตรงกัน");
      return false;
    }
    if (formData.email && !formData.email.match(/^[^\s@]+@[^\s@]+\.[^\s@]+$/)) {
      setError("อีเมลไม่ถูกต้อง");
      return false;
    }
    return true;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!validateForm()) return;

    setLoading(true);

    try {
      const response = await apiService.createStaff({
        hospital_code: formData.hospital_code,
        username: formData.username,
        password: formData.password,
        first_name: formData.first_name || undefined,
        last_name: formData.last_name || undefined,
        email: formData.email || undefined,
        role: formData.role,
      });

      if (!response.success) {
        setError(response.error?.message || "Registration failed");
        return;
      }

      setSuccess(true);
      setTimeout(() => {
        navigate("/login");
      }, 2000);
    } catch (err: unknown) {
      setError(getErrorMessage(err));
    } finally {
      setLoading(false);
    }
  };

  if (success) {
    return (
      <div className="min-h-screen **bg-linear-to-br** from-blue-50 to-teal-50 flex items-center justify-center px-4">
        <Card className="max-w-md w-full text-center p-6 sm:p-8 rounded-xl shadow-2xl backdrop-blur-sm bg-white/80">
          <Alert
            type="success"
            title="สำเร็จ!"
            message="ลงทะเบียนเสร็จสิ้น กำลังเปลี่ยนไปยังหน้าเข้าสู่ระบบ..."
          />
        </Card>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-linear-to-br from-blue-50 to-teal-50 flex items-center justify-center px-4 py-8">
      <div className="w-full max-w-md">
        {/* Header */}
        <div className="text-center mb-8">
          <div className="flex justify-center mb-4">
            <Home className="w-12 h-12 text-blue-600" />
          </div>
          <h1 className="text-3xl font-bold text-gray-900 mb-2">ลงทะเบียน</h1>
          <p className="text-gray-600">สร้างบัญชีพนักงานใหม่</p>
        </div>

        {/* Form Card */}
        <Card padding="lg" className="mb-6">
          {error && (
            <Alert
              type="error"
              message={error}
              onClose={() => setError(null)}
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

            <Input
              label="ยืนยันรหัสผ่าน"
              name="confirm_password"
              type="password"
              value={formData.confirm_password}
              onChange={handleChange}
              placeholder="••••••••"
              required
            />

            <div className="grid grid-cols-2 gap-4">
              <Input
                label="ชื่อ"
                name="first_name"
                type="text"
                value={formData.first_name}
                onChange={handleChange}
                placeholder="First Name"
              />

              <Input
                label="นามสกุล"
                name="last_name"
                type="text"
                value={formData.last_name}
                onChange={handleChange}
                placeholder="Last Name"
              />
            </div>

            <Input
              label="อีเมล"
              name="email"
              type="email"
              value={formData.email}
              onChange={handleChange}
              placeholder="e.g. email@example.com"
            />

            <div>
              <label
                htmlFor="role"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                บทบาท
              </label>
              <select
                id="role"
                name="role"
                value={formData.role}
                onChange={handleChange}
                className="w-full px-4 py-2.5 rounded-lg border border-gray-300 focus:border-blue-600 focus:ring-2 focus:ring-blue-600 focus:ring-opacity-20 focus:outline-none"
              >
                {ROLES.map((role) => (
                  <option key={role.value} value={role.value}>
                    {role.label}
                  </option>
                ))}
              </select>
            </div>

            <Button
              type="submit"
              loading={loading}
              className="w-full"
              size="lg"
            >
              <UserPlus className="w-4 h-4 mr-2" />
              ลงทะเบียน
            </Button>
          </form>

          <div className="mt-6 text-center">
            <p className="text-gray-600 text-sm">
              มีบัญชีแล้ว?{" "}
              <Link
                to="/login"
                className="font-medium text-blue-600 hover:text-blue-700"
              >
                เข้าสู่ระบบที่นี่
              </Link>
            </p>
          </div>
        </Card>
      </div>
    </div>
  );
}
