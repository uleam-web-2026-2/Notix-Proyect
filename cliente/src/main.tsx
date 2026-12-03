import React from 'react'
import ReactDOM from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createBrowserRouter, RouterProvider } from 'react-router-dom'
import { registrarLlegadaSiHayRef } from '@/store/llegada'
import { ApiError } from '@/api/client'

import BienvenidaPage from '@/pages/BienvenidaPage'
import LoginPage from '@/pages/LoginPage'
import RegistroPage from '@/pages/RegistroPage'
import PrivacidadPage from '@/pages/PrivacidadPage'
import TablerosPage from '@/pages/TablerosPage'
import TableroPage from '@/pages/TableroPage'
import PagoPage from '@/pages/PagoPage'
import MiembrosPage from '@/pages/MiembrosPage'
import PerfilPage from '@/pages/PerfilPage'
import ReportesPage from '@/pages/ReportesPage'
import RutaProtegida from '@/components/RutaProtegida'

import './index.css'

// Registra la llegada con ?ref= al cargar la app, antes de cualquier render.
registrarLlegadaSiHayRef()

const qc = new QueryClient({
  defaultOptions: {
    queries: {
      // Sin reintentos para errores 4xx; un reintento para 5xx o error de red.
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) return false
        return failureCount < 1
      },
      staleTime: 30_000,
    },
  },
})

const router = createBrowserRouter([
  { path: '/', element: <BienvenidaPage /> },
  { path: '/login', element: <LoginPage /> },
  { path: '/registro', element: <RegistroPage /> },
  { path: '/privacidad', element: <PrivacidadPage /> },
  {
    element: <RutaProtegida />,
    children: [
      { path: '/tableros', element: <TablerosPage /> },
      { path: '/tableros/:id', element: <TableroPage /> },
      { path: '/tableros/:id/pago', element: <PagoPage /> },
      { path: '/tableros/:id/miembros', element: <MiembrosPage /> },
      { path: '/perfil', element: <PerfilPage /> },
      { path: '/reportes', element: <ReportesPage /> },
    ],
  },
])

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryClientProvider client={qc}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </React.StrictMode>,
)
