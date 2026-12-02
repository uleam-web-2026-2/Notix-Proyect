import { post } from './client'

export interface SugerenciaIA {
  columna_id: number
  titulo: string
  contenido: string
}

export const interpretarFrase = (texto: string) =>
  post<SugerenciaIA>('/tareas/interpretar', { texto })
