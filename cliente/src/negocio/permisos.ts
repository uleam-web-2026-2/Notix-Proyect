/**
 * Reglas de negocio del cliente — fuente única de verdad.
 *
 * Cuando cambie un rol o una regla, cambia SOLO este archivo.
 * Los componentes importan estas funciones en lugar de repetir
 * condiciones sueltas.
 */

import type { Tarea } from '@/types/api'

// ── Tipos mínimos que necesitamos ────────────────────────────────────────────

export interface ContextoTablero {
  /** ID del creador del tablero */
  creadorId: number
  /** ID del usuario autenticado */
  usuarioId: number
}

// ── Reglas ───────────────────────────────────────────────────────────────────

/** El usuario es propietario del tablero. */
export function esPropietario(ctx: ContextoTablero) {
  return ctx.usuarioId === ctx.creadorId
}

/** El usuario puede ver el tablero, sus columnas y sus tareas. */
export function puedeVerTablero(_ctx: ContextoTablero) {
  // Propietario y colaborador activo pueden ver.
  // La API ya filtra el acceso; aquí lo usamos para ocultar elementos de UI.
  return true
}

/** El usuario puede crear tareas y comentarios en el tablero. */
export function puedeCrearTarea(_ctx: ContextoTablero) {
  return true // propietario y colaborador
}

/** El usuario puede editar, mover o eliminar esta tarea concreta. */
export function puedeEditarTarea(ctx: ContextoTablero, tarea: Tarea) {
  return esPropietario(ctx) || tarea.creador_id === ctx.usuarioId
}

/** Solo el propietario puede cambiar el estado de una tarea. */
export function puedeCambiarEstado(ctx: ContextoTablero) {
  return esPropietario(ctx)
}

/** Solo el propietario puede crear, renombrar o eliminar columnas. */
export function puedeGestionarColumnas(ctx: ContextoTablero) {
  return esPropietario(ctx)
}

/** Solo el propietario puede editar o eliminar el tablero. */
export function puedeEditarTablero(ctx: ContextoTablero) {
  return esPropietario(ctx)
}

/** Solo el propietario puede ver, invitar o revocar miembros. */
export function puedeGestionarMiembros(ctx: ContextoTablero) {
  return esPropietario(ctx)
}

/** Solo el propietario puede pagar el tablero. */
export function puedePagar(ctx: ContextoTablero) {
  return esPropietario(ctx)
}

/** Solo cuentas con rol 'propietario' (global) pueden ver reportes. */
export function puedeVerReportes(rolGlobal: string | undefined) {
  return rolGlobal === 'propietario'
}
