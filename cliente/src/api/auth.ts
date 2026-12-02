import { get, post } from './client'
import type { LoginRequest, LoginResponse, RegistroRequest, RegistroResponse, Usuario } from '@/types/api'

export const login = (datos: LoginRequest) =>
  post<LoginResponse>('/login', datos, true)

export const registro = (datos: RegistroRequest) =>
  post<RegistroResponse>('/registro', datos, true)

export const getUsuario = (id: number) =>
  get<Usuario>(`/usuarios/${id}`)
