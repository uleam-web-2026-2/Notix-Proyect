// Tipos escritos a mano desde docs/openapi.yaml.
// Nombres exactamente como en el backend (en español, sin traducir).
// Actualizar aquí cuando cambie el contrato.

export interface ErrorRespuesta {
  error: { code: string; message: string }
}

// ── Autenticación ──────────────────────────────────────────────────────────

export interface LoginRequest {
  correo: string
  clave: string
}

export interface LoginResponse {
  token: string
  token_type: 'Bearer'
  expires_at: string
  usuario: {
    id: number
    nombre: string
    correo: string
    rol: 'propietario' | 'colaborador'
  }
}

export interface RegistroRequest {
  nombre: string
  correo: string
  clave: string
  ref?: string
  llegada_en?: string
  acepta_contacto?: boolean
}

export interface RegistroResponse {
  id: number
  nombre: string
  correo: string
  rol: 'propietario' | 'colaborador'
  origen: string
  acepta_contacto: boolean
}

// ── Usuarios ───────────────────────────────────────────────────────────────

export interface Usuario {
  id: number
  nombre: string
  correo?: string // solo cuando es uno mismo
  creado: string
}

// ── Tableros ───────────────────────────────────────────────────────────────

export type PlanTablero = 'prueba' | 'pro'

export interface Tablero {
  id: number
  titulo: string
  descripcion: string
  plan: PlanTablero
  prueba_hasta: string | null
  creador_id: number
  creado: string
}

export interface TableroCreate {
  titulo: string
  descripcion?: string
}

export interface TableroUpdate {
  titulo?: string
  descripcion?: string
}

// ── Columnas ───────────────────────────────────────────────────────────────

export interface Columna {
  id: number
  nombre: string
  orden: number
  tablero_id: number
}

export interface ColumnaCreate {
  nombre: string
}

export interface ColumnaUpdate {
  nombre?: string
  orden?: number
}

// ── Tareas ─────────────────────────────────────────────────────────────────

export type EstadoTarea = 'pendiente' | 'en_proceso' | 'completado'
export type PrioridadTarea = 'baja' | 'media' | 'alta'

export interface Tarea {
  id: number
  titulo: string
  contenido: string
  estado: EstadoTarea
  prioridad: PrioridadTarea
  fecha_limite: string | null
  columna_id: number
  creador_id: number
  creado: string
}

export interface TareaCreate {
  titulo: string
  columna_id: number
  contenido?: string
  prioridad?: PrioridadTarea
  fecha_limite?: string | null
}

export interface TareaUpdate {
  titulo?: string
  contenido?: string
  prioridad?: PrioridadTarea
  fecha_limite?: string | null
  columna_id?: number
  // NOTA: nunca incluyas "estado" aquí; el backend lo rechaza con 400
}

export interface CambiarEstadoRequest {
  estado: EstadoTarea
  columna_id?: number
}

// ── Compartidos ────────────────────────────────────────────────────────────

export interface TableroCompartido {
  id: number
  tablero_id: number
  usuario_id: number
  usuario_nombre: string
  rol_en_tablero: 'propietario' | 'colaborador'
  estado_invitacion: 'pendiente' | 'activo' | 'revocado'
}

export interface InvitarRequest {
  correo: string
}

// ── Comentarios ────────────────────────────────────────────────────────────

export interface Comentario {
  id: number
  texto: string
  tarea_id: number
  autor_id: number
  autor_nombre: string
  creado: string
}

export interface ComentarioCreate {
  texto: string
}

// ── Pagos ──────────────────────────────────────────────────────────────────

export type EstadoPago = 'pendiente' | 'aprobado' | 'rechazado' | 'vencido' | 'anulado'
export type MetodoPago = 'tarjeta' | 'deuna' | 'efectivo'

export interface Pago {
  tablero_id: number
  metodo: MetodoPago
  referencia?: string
  estado: EstadoPago
  monto: number
  cupon: string
  monto_cobrado: number
  motivo: string
  expira_en?: string
}

export interface PagoNuevo {
  metodo: MetodoPago
  tarjeta?: string
  cupon?: string
}

// ── WebSocket ──────────────────────────────────────────────────────────────

export interface AvisoWS {
  tipo: string
  id: number
  estado?: string
}
