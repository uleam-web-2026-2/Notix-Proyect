import { get, post, patch, del } from './client'
import type { Tarea, TareaCreate, TareaUpdate, CambiarEstadoRequest } from '@/types/api'

export const listarTareas = (tableroId: number) =>
  get<Tarea[]>(`/tableros/${tableroId}/tareas`)

export const getTarea = (id: number) =>
  get<Tarea>(`/tareas/${id}`)

export const crearTarea = (datos: TareaCreate) =>
  post<Tarea>('/tareas', datos)

export const actualizarTarea = (id: number, datos: TareaUpdate) =>
  patch<Tarea>(`/tareas/${id}`, datos)

export const cambiarEstadoTarea = (id: number, datos: CambiarEstadoRequest) =>
  patch<Tarea>(`/tareas/${id}/estado`, datos)

export const eliminarTarea = (id: number) =>
  del(`/tareas/${id}`)

// Mover de columna: usa PATCH /tareas/{id} con columna_id.
// No usa /estado; el estado no cambia al mover.
export const moverTarea = (id: number, columnaId: number) =>
  patch<Tarea>(`/tareas/${id}`, { columna_id: columnaId } as TareaUpdate)
