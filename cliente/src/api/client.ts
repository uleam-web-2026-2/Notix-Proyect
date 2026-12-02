/// <reference types="vite/client" />

// Capa única de acceso a la API.
// Es el único lugar que conoce VITE_API_URL y el formato de error.
// Ninguna otra capa llama a fetch directamente.

import type { ErrorRespuesta } from '@/types/api'

const API_URL = import.meta.env.VITE_API_URL as string

if (!API_URL) {
  console.warn('VITE_API_URL no está configurada')
}

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

export function tokenGuardado(): string | null {
  return localStorage.getItem('notix_token')
}

async function manejarRespuesta<T>(resp: Response): Promise<T> {
  if (resp.ok) {
    if (resp.status === 204) return undefined as T
    return resp.json() as Promise<T>
  }
  let err: ErrorRespuesta
  try {
    err = await resp.json()
  } catch {
    throw new ApiError(resp.status, 'network_error', 'Error de red.')
  }
  throw new ApiError(resp.status, err.error?.code ?? 'api_error', err.error?.message ?? 'Error desconocido.')
}

export async function get<T>(ruta: string): Promise<T> {
  const tok = tokenGuardado()
  const resp = await fetch(`${API_URL}${ruta}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(tok ? { Authorization: `Bearer ${tok}` } : {}),
    },
  })
  return manejarRespuesta<T>(resp)
}

export async function post<T>(ruta: string, cuerpo: unknown, sinToken = false): Promise<T> {
  const tok = tokenGuardado()
  const resp = await fetch(`${API_URL}${ruta}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(!sinToken && tok ? { Authorization: `Bearer ${tok}` } : {}),
    },
    body: JSON.stringify(cuerpo),
  })
  return manejarRespuesta<T>(resp)
}

export async function patch<T>(ruta: string, cuerpo: unknown): Promise<T> {
  const tok = tokenGuardado()
  const resp = await fetch(`${API_URL}${ruta}`, {
    method: 'PATCH',
    headers: {
      'Content-Type': 'application/json',
      ...(tok ? { Authorization: `Bearer ${tok}` } : {}),
    },
    body: JSON.stringify(cuerpo),
  })
  return manejarRespuesta<T>(resp)
}

export async function del(ruta: string): Promise<void> {
  const tok = tokenGuardado()
  const resp = await fetch(`${API_URL}${ruta}`, {
    method: 'DELETE',
    headers: {
      'Content-Type': 'application/json',
      ...(tok ? { Authorization: `Bearer ${tok}` } : {}),
    },
  })
  return manejarRespuesta<void>(resp)
}
