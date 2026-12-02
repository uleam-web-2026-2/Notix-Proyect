// Gestión del token y datos del usuario en localStorage.
// No usa ningún framework de estado global: es solo localStorage + helpers.

const TOKEN_KEY = 'notix_token'
const USER_KEY = 'notix_user'

export interface SesionGuardada {
  id: number
  nombre: string
  correo: string
  rol: 'propietario' | 'colaborador'
}

export function guardarSesion(token: string, usuario: SesionGuardada) {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USER_KEY, JSON.stringify(usuario))
}

export function borrarSesion() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

export function obtenerToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function obtenerUsuario(): SesionGuardada | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as SesionGuardada
  } catch {
    return null
  }
}

export function estaSesionActiva(): boolean {
  return obtenerToken() !== null && obtenerUsuario() !== null
}
