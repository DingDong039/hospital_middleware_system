import { RouteObject } from 'react-router-dom'
import LoginPage from '@/pages/LoginPage'
import RegisterPage from '@/pages/RegisterPage'
import SearchPage from '@/pages/SearchPage'
import Layout from '@/components/Layout'
import PrivateRoute from '@/components/PrivateRoute'

export const publicRoutes: RouteObject[] = [
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/register',
    element: <RegisterPage />,
  },
]

export const privateRoutes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      {
        path: '/search',
        element: <SearchPage />,
      },
      {
        index: true,
        path: '/',
        element: <PrivateRoute><SearchPage /></PrivateRoute>,
      },
    ],
  },
]
