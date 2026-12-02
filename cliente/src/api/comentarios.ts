import { get, post } from './client'
import type { Comentario, ComentarioCreate } from '@/types/api'

export const listarComentarios = (tareaId: number) =>
  get<Comentario[]>(`/tareas/${tareaId}/comentarios`)

export const crearComentario = (tareaId: number, datos: ComentarioCreate) =>
  post<Comentario>(`/tareas/${tareaId}/comentarios`, datos)
