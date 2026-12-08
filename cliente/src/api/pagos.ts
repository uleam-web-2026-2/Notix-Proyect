import { get, post } from './client'
import type { Pago, PagoNuevo } from '@/types/api'

export const getPago = (tableroId: number) =>
  get<Pago>(`/tableros/${tableroId}/pago`)

export const pagar = (tableroId: number, datos: PagoNuevo) =>
  post<Pago>(`/tableros/${tableroId}/pago`, datos)

export const confirmarPago = (tableroId: number, comprobante = '') =>
  post<Pago>(`/tableros/${tableroId}/pago/confirmar`, { comprobante })
