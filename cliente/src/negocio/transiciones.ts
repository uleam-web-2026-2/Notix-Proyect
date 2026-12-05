/**
 * Tabla de transiciones de estado válidas para las tareas.
 *
 * Refleja internal/services/negocio/transiciones.go del backend.
 * Si se añade un estado nuevo en el backend, cambia SOLO este archivo
 * en el cliente.
 *
 * Estados: 'pendiente' | 'en_proceso' | 'completado'
 * Transiciones permitidas:
 *   pendiente  → en_proceso
 *   en_proceso → pendiente
 *   en_proceso → completado
 *   completado → en_proceso
 */

import type { EstadoTarea } from '@/types/api'

/** Destinos válidos desde cada estado. */
export const TRANSICIONES: Record<EstadoTarea, EstadoTarea[]> = {
  pendiente:   ['en_proceso'],
  en_proceso:  ['pendiente', 'completado'],
  completado:  ['en_proceso'],
}

/** Etiqueta legible para el botón de cada transición. */
export const ETIQUETA_TRANSICION: Record<EstadoTarea, string> = {
  pendiente:   'Volver a Pendiente',
  en_proceso:  'Iniciar (En proceso)',
  completado:  'Completar',
}

/** Devuelve las transiciones válidas desde el estado actual. */
export function transicionesDesde(estado: EstadoTarea): EstadoTarea[] {
  return TRANSICIONES[estado] ?? []
}
