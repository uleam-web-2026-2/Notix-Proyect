import { get, post, patch, del } from './client'
import type {
  Tablero, TableroCreate, TableroUpdate,
  Columna, ColumnaCreate, ColumnaUpdate,
  TableroCompartido, InvitarRequest,
} from '@/types/api'

// ── Tableros ───────────────────────────────────────────────────────────────

export const listarTableros = () =>
  get<Tablero[]>('/tableros')

export const getTablero = (id: number) =>
  get<Tablero>(`/tableros/${id}`)

export const crearTablero = (datos: TableroCreate) =>
  post<Tablero>('/tableros', datos)

export const actualizarTablero = (id: number, datos: TableroUpdate) =>
  patch<Tablero>(`/tableros/${id}`, datos)

export const eliminarTablero = (id: number) =>
  del(`/tableros/${id}`)

// ── Columnas ───────────────────────────────────────────────────────────────

export const listarColumnas = (tableroId: number) =>
  get<Columna[]>(`/tableros/${tableroId}/columnas`)

export const crearColumna = (tableroId: number, datos: ColumnaCreate) =>
  post<Columna>(`/tableros/${tableroId}/columnas`, datos)

export const actualizarColumna = (id: number, datos: ColumnaUpdate) =>
  patch<Columna>(`/columnas/${id}`, datos)

export const eliminarColumna = (id: number) =>
  del(`/columnas/${id}`)

// ── Compartidos ────────────────────────────────────────────────────────────

export const listarCompartidos = (tableroId: number) =>
  get<TableroCompartido[]>(`/tableros/${tableroId}/compartidos`)

export const invitar = (tableroId: number, datos: InvitarRequest) =>
  post<TableroCompartido>(`/tableros/${tableroId}/compartidos`, datos)

export const revocarCompartido = (id: number) =>
  del(`/compartidos/${id}`)
