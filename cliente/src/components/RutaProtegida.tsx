import { Navigate, Outlet } from 'react-router-dom'
import { estaSesionActiva } from '@/store/auth'

export default function RutaProtegida() {
  if (!estaSesionActiva()) {
    return <Navigate to="/login" replace />
  }
  return <Outlet />
}
