# Phase 7: Frontend (React + Tailwind)

## 🎯 Goal
สร้าง Frontend สำหรับ Hospital Staff ใช้งาน:
1. Login Page
2. Patient Search Dashboard
3. Professional hospital theme

## 🎨 Design Concept

**Theme**: Clean, Professional, Healthcare
- Primary Color: Blue (#0066CC) - Trust & Healthcare
- Secondary: Teal (#008080) - Medical
- Background: Light Gray (#F5F7FA)
- Text: Dark Gray (#333333)

## 📱 Pages

### Page 7.1: Login Page
```
┌─────────────────────────────────────────────────────────────┐
│                                                             │
│                    🏥 Hospital Middleware                   │
│                                                             │
│              ┌─────────────────────────────────┐            │
│              │                                 │            │
│              │  Select Hospital               ▼│            │
│              └─────────────────────────────────┘            │
│                                                             │
│              ┌─────────────────────────────────┐            │
│              │  Username                       │            │
│              └─────────────────────────────────┘            │
│                                                             │
│              ┌─────────────────────────────────┐            │
│              │  Password                     👁│            │
│              └─────────────────────────────────┘            │
│                                                             │
│              ┌─────────────────────────────────┐            │
│              │          🔐 Login               │            │
│              └─────────────────────────────────┘            │
│                                                             │
│                    Don't have account?                      │
│                    Create new staff →                       │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Page 7.2: Patient Search Dashboard
```
┌─────────────────────────────────────────────────────────────┐
│  🏥 Hospital A                              👤 john.doe [↪]│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  Patient Search                                             │
│  ─────────────────────────────────────────────────────────  │
│                                                             │
│  ┌──────────────────┐  ┌──────────────────┐                 │
│  │ National ID      │  │ Passport ID      │                 │
│  └──────────────────┘  └──────────────────┘                 │
│                                                             │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────┐│
│  │ First Name       │  │ Middle Name      │  │ Last Name  ││
│  └──────────────────┘  └──────────────────┘  └────────────┘│
│                                                             │
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────┐│
│  │ Date of Birth    │  │ Phone Number     │  │ Email      ││
│  └──────────────────┘  └──────────────────┘  └────────────┘│
│                                                             │
│  ┌─────────┐  ┌─────────┐                                   │
│  │ 🔍 Search│  │ ↺ Clear │                                   │
│  └─────────┘  └─────────┘                                   │
│                                                             │
│  ─────────────────────────────────────────────────────────  │
│  Results (3 patients found)                                 │
│  ─────────────────────────────────────────────────────────  │
│                                                             │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ HN: HN001234 | สมชาย ใจดี (Somchai Jaidee)              ││
│  │ ID: 1234567890123 | DOB: 1990-01-15 | M                 ││
│  │ 📞 081-234-5678 | ✉️ somchai@email.com                   ││
│  └─────────────────────────────────────────────────────────┘│
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 📁 Project Structure

```
frontend/
├── index.html
├── package.json
├── vite.config.ts
├── tailwind.config.js
├── tsconfig.json
├── src/
│   ├── main.tsx
│   ├── App.tsx
│   ├── index.css                 # Tailwind imports
│   │
│   ├── components/
│   │   ├── ui/                   # Reusable UI components
│   │   │   ├── Button.tsx
│   │   │   ├── Input.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── Alert.tsx
│   │   │   └── Loading.tsx
│   │   ├── layout/
│   │   │   ├── Header.tsx
│   │   │   └── Layout.tsx
│   │   └── patient/
│   │       ├── SearchForm.tsx
│   │       └── PatientCard.tsx
│   │
│   ├── pages/
│   │   ├── LoginPage.tsx
│   │   ├── RegisterPage.tsx
│   │   └── SearchPage.tsx
│   │
│   ├── hooks/
│   │   ├── useAuth.ts
│   │   └── usePatientSearch.ts
│   │
│   ├── services/
│   │   ├── api.ts                # Axios instance
│   │   ├── authService.ts
│   │   └── patientService.ts
│   │
│   ├── stores/
│   │   └── authStore.ts          # Zustand store
│   │
│   └── types/
│       ├── auth.ts
│       └── patient.ts
│
└── public/
    └── hospital-icon.svg
```

## 🤖 AI Prompt

```
สร้าง React Frontend สำหรับ Hospital Middleware:

Tech Stack:
- React 19
- Vite
- TypeScript
- Tailwind CSS v4
- React Router v7
- Zustand (state management)
- Axios (HTTP client)

Pages:
1. Login Page - Select hospital, username, password
2. Register Page - Create new staff
3. Search Page - Patient search with filters

Design Requirements:
- Professional hospital theme
- Clean, minimal design
- Thai/English text support
- Responsive (mobile-friendly)
- Loading states
- Error handling with toast/alert

Features:
1. JWT authentication with localStorage
2. Protected routes
3. Hospital selection dropdown
4. Patient search form with all optional fields
5. Patient results as cards
6. Logout functionality

Files to create:
1. Setup: package.json, vite.config.ts, tailwind.config.js
2. API: src/services/api.ts, authService.ts, patientService.ts
3. Auth: src/stores/authStore.ts, useAuth.ts
4. Pages: LoginPage.tsx, RegisterPage.tsx, SearchPage.tsx
5. Components: Input, Button, Card, PatientCard, SearchForm

Follow principles:
- Component-based architecture
- Custom hooks for logic
- Type-safe with TypeScript
- Minimal dependencies
```

## 📝 Code Examples

### API Service
```typescript
// src/services/api.ts
import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default api;
```

### Auth Store (Zustand)
```typescript
// src/stores/authStore.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface Staff {
  id: string;
  username: string;
  hospital: {
    code: string;
    name_en: string;
  };
}

interface AuthState {
  token: string | null;
  staff: Staff | null;
  isAuthenticated: boolean;
  login: (token: string, staff: Staff) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      staff: null,
      isAuthenticated: false,
      login: (token, staff) => set({ token, staff, isAuthenticated: true }),
      logout: () => set({ token: null, staff: null, isAuthenticated: false }),
    }),
    { name: 'auth-storage' }
  )
);
```

### Patient Card Component
```typescript
// src/components/patient/PatientCard.tsx
import { Patient } from '../../types/patient';

interface PatientCardProps {
  patient: Patient;
}

export function PatientCard({ patient }: PatientCardProps) {
  return (
    <div className="bg-white rounded-lg shadow-md p-4 border-l-4 border-blue-500">
      <div className="flex justify-between items-start">
        <div>
          <span className="text-sm text-gray-500">HN: {patient.patient_hn}</span>
          <h3 className="font-semibold text-lg">
            {patient.first_name_th} {patient.last_name_th}
          </h3>
          <p className="text-gray-600">
            {patient.first_name_en} {patient.last_name_en}
          </p>
        </div>
        <span className={`px-2 py-1 rounded text-sm ${
          patient.gender === 'M' ? 'bg-blue-100 text-blue-800' : 'bg-pink-100 text-pink-800'
        }`}>
          {patient.gender === 'M' ? 'ชาย' : 'หญิง'}
        </span>
      </div>
      
      <div className="mt-3 grid grid-cols-2 gap-2 text-sm text-gray-600">
        {patient.national_id && (
          <div>🪪 {patient.national_id}</div>
        )}
        {patient.date_of_birth && (
          <div>📅 {patient.date_of_birth}</div>
        )}
        {patient.phone_number && (
          <div>📞 {patient.phone_number}</div>
        )}
        {patient.email && (
          <div>✉️ {patient.email}</div>
        )}
      </div>
    </div>
  );
}
```

## ✅ Acceptance Criteria

1. Login page functional
2. Register page functional
3. Patient search with all filters
4. JWT stored and sent with requests
5. Protected routes redirect to login
6. Responsive design
7. Loading states shown
8. Error messages displayed
9. Logout clears session

## 🔧 Development Commands

```bash
# Create project
npm create vite@latest frontend -- --template react-ts

# Install dependencies
npm install axios zustand react-router-dom

# Install Tailwind v4
npm install tailwindcss @tailwindcss/vite

# Start dev server
npm run dev
```
