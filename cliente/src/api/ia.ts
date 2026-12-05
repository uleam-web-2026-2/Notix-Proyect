import { post } from './client'
import type { PrioridadTarea } from '@/types/api'

export interface SugerenciaIA {
  columna_id: number
  titulo: string
  contenido: string
  prioridad: PrioridadTarea        // "baja", "media" o "alta"
  fecha_limite?: string | null     // "AAAA-MM-DD" o ausente
}

export const interpretarFrase = (texto: string) =>
  post<SugerenciaIA>('/tareas/interpretar', { texto })
