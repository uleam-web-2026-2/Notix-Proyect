import { useState, useRef, useEffect, type ReactNode } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  DndContext, type DragEndEvent, closestCenter,
  PointerSensor, TouchSensor, useSensor, useSensors, useDroppable,
} from '@dnd-kit/core'
import { SortableContext, verticalListSortingStrategy, useSortable } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { getTablero, listarColumnas, crearColumna, actualizarColumna, eliminarColumna } from '@/api/tableros'
import { listarTareas, crearTarea, actualizarTarea, eliminarTarea, moverTarea, cambiarEstadoTarea } from '@/api/tareas'
import { obtenerUsuario } from '@/store/auth'
import { ApiError } from '@/api/client'
import { useWebSocket } from '@/hooks/useWebSocket'
import AsistentePanel from '@/pages/AsistentePanel'
import ComentariosPanel from '@/pages/ComentariosPanel'
import {
  esPropietario, puedeEditarTarea, puedeCambiarEstado,
  puedeGestionarColumnas, type ContextoTablero,
} from '@/negocio/permisos'
import { transicionesDesde } from '@/negocio/transiciones'
import type { Tarea, EstadoTarea, AvisoWS, PrioridadTarea, Columna } from '@/types/api'
import type { SugerenciaIA } from '@/api/ia'

// ── helpers de presentación ───────────────────────────────────────────────────

function estadoTexto(e: EstadoTarea) {
  if (e === 'en_proceso') return { texto: 'En proceso', color: '#1d4ed8' }
  if (e === 'completado')  return { texto: 'Completado',  color: '#15803d' }
  return                          { texto: 'Pendiente',   color: '#b45309' }
}
function prioridadColor(p: string) {
  if (p === 'alta')  return { texto: 'Alta',  color: '#b91c1c' }
  if (p === 'media') return { texto: 'Media', color: '#92400e' }
  return                    { texto: 'Baja',  color: '#166534' }
}

// ── Iconos SVG inline (sin dependencias) ─────────────────────────────────────

function IconMas() {
  return (
    <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor" aria-hidden>
      <circle cx="3" cy="8" r="1.5"/>
      <circle cx="8" cy="8" r="1.5"/>
      <circle cx="13" cy="8" r="1.5"/>
    </svg>
  )
}
function IconComentario() {
  return (
    <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M12 1H2a1 1 0 00-1 1v7a1 1 0 001 1h2l2 3 2-3h4a1 1 0 001-1V2a1 1 0 00-1-1z"/>
    </svg>
  )
}
function IconEditar() {
  return (
    <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M9.5 2.5l2 2-7 7H2.5v-2l7-7z"/>
    </svg>
  )
}
function IconEliminar() {
  return (
    <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M2 3.5h10M5 3.5V2.5a.5.5 0 01.5-.5h3a.5.5 0 01.5.5v1M5.5 6v4M8.5 6v4M3 3.5l.6 7.6a.5.5 0 00.5.4h5.8a.5.5 0 00.5-.4L11 3.5"/>
    </svg>
  )
}
function IconChevronLeft() {
  return (
    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M10 3L5 8l5 5"/>
    </svg>
  )
}
function IconChevronRight() {
  return (
    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M6 3l5 5-5 5"/>
    </svg>
  )
}

// ── Menú flotante con iconos ──────────────────────────────────────────────────

function MenuFlotanteIconos({ items, onCerrar }: {
  items: { label: string; icon: () => JSX.Element; peligro?: boolean; onClick: () => void }[]
  onCerrar: () => void
}) {
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    function click(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) onCerrar()
    }
    document.addEventListener('mousedown', click)
    return () => document.removeEventListener('mousedown', click)
  }, [onCerrar])
  return (
    <div ref={ref} className="nb-menu">
      {items.map(it => (
        <button
          key={it.label}
          className={it.peligro ? 'peligro' : ''}
          onClick={() => { it.onClick(); onCerrar() }}
          style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}
        >
          <it.icon />
          {it.label}
        </button>
      ))}
    </div>
  )
}

// ── Botón flecha (área táctil 44 px, visual 28 px) ───────────────────────────

function BtnFlecha({ dir, columna, puedeEditar, onClick }: {
  dir: 'prev' | 'next'
  columna: { id: number; nombre: string } | null
  puedeEditar: boolean
  onClick: () => void
}) {
  const activo = !!columna && puedeEditar
  const label = !puedeEditar
    ? 'Solo puedes mover tus propias tareas'
    : columna
      ? dir === 'prev'
        ? `Mover a la columna anterior: ${columna.nombre}`
        : `Mover a la columna siguiente: ${columna.nombre}`
      : dir === 'prev' ? 'Sin columna anterior' : 'Sin columna siguiente'

  return (
    /* Wrapper con área táctil 44 px, visual 28 px */
    <button
      className="nb-flecha-btn"
      aria-label={label}
      aria-disabled={!activo}
      disabled={!activo}
      onClick={activo ? onClick : undefined}
      title={label}
      style={{ opacity: activo ? 1 : 0.3 }}
    >
      {dir === 'prev' ? <IconChevronLeft /> : <IconChevronRight />}
    </button>
  )
}

// ── Menú flotante simple (reutilizado en la barra) ───────────────────────────

// ── Columna droppable ─────────────────────────────────────────────────────────

function ColumnaDroppable({ id, children }: { id: number; children: ReactNode }) {
  const { setNodeRef, isOver } = useDroppable({ id: `columna-${id}` })
  return (
    <div ref={setNodeRef} className={`nb-columna${isOver ? ' over' : ''}`}>
      {children}
    </div>
  )
}

// ── Tarjeta de tarea ──────────────────────────────────────────────────────────

function TarjetaTarea({ tarea, ctx, columnas, onEdit, onDelete, onEstado, onMover, onComentarios }: {
  tarea: Tarea
  ctx: ContextoTablero
  columnas: Columna[]
  onEdit: (t: Tarea) => void
  onDelete: (t: Tarea) => void
  onEstado: (t: Tarea, e: EstadoTarea) => void
  onMover: (tareaId: number, columnaId: number) => Promise<void>
  onComentarios: (t: Tarea) => void
}) {
  const puedeEditar = puedeEditarTarea(ctx, tarea)
  const puedeEstado = puedeCambiarEstado(ctx)
  const [menuAbierto, setMenuAbierto] = useState(false)
  const [menuEstado, setMenuEstado] = useState(false)
  const refEstado = useRef<HTMLDivElement>(null)

  // Cierra el menú de estado al hacer clic fuera
  useEffect(() => {
    // Usa 'click' con setTimeout para que en móvil el tap en un item del menú
    // se procese ANTES de que el listener de cierre lo detecte como "click fuera".
    // Con 'mousedown' en táctil, el cierre se dispara antes del click del item.
    function handleClickFuera(e: MouseEvent) {
      if (refEstado.current && !refEstado.current.contains(e.target as Node)) {
        setMenuEstado(false)
      }
    }
    if (menuEstado) {
      const id = setTimeout(() => document.addEventListener('click', handleClickFuera), 0)
      return () => { clearTimeout(id); document.removeEventListener('click', handleClickFuera) }
    }
    return undefined
  }, [menuEstado])

  // Columnas ordenadas para las flechas
  const colsOrdenadas = [...columnas].sort((a, b) => a.orden - b.orden)
  const idxActual   = colsOrdenadas.findIndex(c => c.id === tarea.columna_id)
  const colAnterior  = idxActual > 0 ? colsOrdenadas[idxActual - 1] : null
  const colSiguiente = idxActual >= 0 && idxActual < colsOrdenadas.length - 1 ? colsOrdenadas[idxActual + 1] : null

  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: `tarea-${tarea.id}`,
    disabled: !puedeEditar,
  })
  const dragStyle = { transform: CSS.Transform.toString(transform), transition, opacity: isDragging ? 0.5 : 1 }

  const { texto: estTexto, color: estColor } = estadoTexto(tarea.estado)
  const { texto: priTexto, color: priColor } = prioridadColor(tarea.prioridad)
  const transiciones = transicionesDesde(tarea.estado)

  // Menú ⋯: Comentarios, Editar, Eliminar
  const itemsMenu = [
    { label: 'Comentarios', icon: IconComentario, onClick: () => onComentarios(tarea) },
    ...(puedeEditar ? [{ label: 'Editar', icon: IconEditar, onClick: () => onEdit(tarea) }] : []),
    ...(puedeEditar ? [{ label: 'Eliminar', icon: IconEliminar, peligro: true, onClick: () => onDelete(tarea) }] : []),
  ]

  return (
    <div ref={setNodeRef} style={dragStyle} className="nb-tarea">
      {/* Fila 1: título + botón ⋯ */}
      <div className="nb-tarea-fila1">
        <p
          {...(puedeEditar ? { ...attributes, ...listeners } : {})}
          className="nb-tarea-titulo"
          style={{ cursor: puedeEditar ? 'grab' : 'default' }}
        >
          {tarea.titulo}
        </p>
        {/* Botón ⋯: área táctil 44 px, visual 32 px */}
        <div className="nb-tarea-mas">
          <button
            className="nb-btn-mas"
            aria-label="Opciones de la tarea"
            onClick={() => setMenuAbierto(v => !v)}
          >
            <IconMas />
          </button>
          {menuAbierto && (
            <MenuFlotanteIconos items={itemsMenu} onCerrar={() => setMenuAbierto(false)} />
          )}
        </div>
      </div>

      {/* Fila 2: chips + flechas — todo en una línea */}
      <div className="nb-tarea-pie">
        {/* Chip de estado: botón para propietario, texto para colaborador */}
        {puedeEstado && transiciones.length > 0 ? (
          <div ref={refEstado} style={{ position: 'relative' }}>
            <button
              className="nb-chip nb-chip-btn"
              style={{ background: `${estColor}1a`, color: estColor, borderColor: `${estColor}40` }}
              onPointerDown={e => e.stopPropagation()} /* evita que DnD capture el toque */
              onClick={() => setMenuEstado(v => !v)}
              aria-label={`Estado: ${estTexto}. Toca para cambiar`}
            >
              {estTexto}
              <svg width="10" height="10" viewBox="0 0 10 10" fill="currentColor" style={{ marginLeft: '3px', flexShrink: 0 }}>
                <path d="M2 3.5l3 3 3-3" stroke="currentColor" strokeWidth="1.5" fill="none" strokeLinecap="round" strokeLinejoin="round"/>
              </svg>
            </button>
            {menuEstado && (
              <div
                className="nb-menu"
                style={{ top: 'calc(100% + 4px)', bottom: 'auto', right: 'auto', left: 0, minWidth: '150px', zIndex: 200 }}
              >
                {transiciones.map(dest => (
                  <button
                    key={dest}
                    onPointerDown={e => e.stopPropagation()}
                    onClick={() => { onEstado(tarea, dest); setMenuEstado(false) }}
                  >
                    {estadoTexto(dest).texto}
                  </button>
                ))}
              </div>
            )}
          </div>
        ) : (
          <span
            className="nb-chip"
            style={{ background: `${estColor}1a`, color: estColor, borderColor: `${estColor}40` }}
          >
            {estTexto}
          </span>
        )}

        {/* Chip de prioridad */}
        <span
          className="nb-chip"
          style={{ background: `${priColor}1a`, color: priColor, borderColor: `${priColor}30` }}
        >
          {priTexto}
        </span>

        {/* Flechas: área táctil 44 px con padding, visual 28 px */}
        <div className="nb-tarea-flechas">
          <BtnFlecha
            dir="prev"
            columna={colAnterior}
            puedeEditar={puedeEditar}
            onClick={() => colAnterior && onMover(tarea.id, colAnterior.id)}
          />
          <BtnFlecha
            dir="next"
            columna={colSiguiente}
            puedeEditar={puedeEditar}
            onClick={() => colSiguiente && onMover(tarea.id, colSiguiente.id)}
          />
        </div>
      </div>
    </div>
  )
}

// ── Página principal ──────────────────────────────────────────────────────────

export default function TableroPage() {
  const { id } = useParams<{ id: string }>()
  const tableroId = Number(id)
  const qc = useQueryClient()
  const usuario = obtenerUsuario()

  const [errorPagina,     setErrorPagina]     = useState('')
  const [avisoWS,         setAvisoWS]         = useState<
    | { tipo: 'pago_aprobado' }
    | { tipo: 'pago_rechazado' }
    | { tipo: 'estado_cambiado'; tareaId: number }
    | null
  >(null)
  const [modalTarea,      setModalTarea]      = useState<null | { tipo: 'crear'; columnaId: number } | { tipo: 'editar'; tarea: Tarea }>(null)
  const [modalColumna,    setModalColumna]    = useState<null | 'crear' | { tipo: 'editar'; id: number; nombre: string } | { tipo: 'eliminar'; id: number }>(null)
  const [inputNombre,     setInputNombre]     = useState('')
  const [inputTitulo,     setInputTitulo]     = useState('')
  const [inputContenido,  setInputContenido]  = useState('')
  const [inputFechaLimite, setInputFechaLimite] = useState('')
  const [inputPrioridad,  setInputPrioridad]  = useState<PrioridadTarea>('media')
  const [errorModal,      setErrorModal]      = useState('')
  const [mostrarAsistente, setMostrarAsistente] = useState(false)
  const [tareaComentarios, setTareaComentarios] = useState<number | null>(null)
  const [creandoBasicas,  setCreandoBasicas]  = useState(false)

  useWebSocket({
    onAviso: (a: AvisoWS) => {
      if (a.tipo === 'estado_cambiado') {
        qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
        setAvisoWS({ tipo: 'estado_cambiado', tareaId: a.id })
      } else if (a.id === tableroId) {
        qc.invalidateQueries({ queryKey: ['tareas',  tableroId] })
        qc.invalidateQueries({ queryKey: ['tablero', tableroId] })
        if (a.tipo === 'pago_aprobado')      setAvisoWS({ tipo: 'pago_aprobado' })
        else if (a.tipo === 'pago_rechazado') setAvisoWS({ tipo: 'pago_rechazado' })
      }
    },
  })

  const { data: tablero, isLoading: cargandoTablero, isError: errorCargandoTablero, error: detalleErrorTablero } = useQuery({
    queryKey: ['tablero', tableroId], queryFn: () => getTablero(tableroId),
  })
  const { data: columnasData, isLoading: cargandoColumnas, isError: errorCargandoColumnas } = useQuery({
    queryKey: ['columnas', tableroId], queryFn: () => listarColumnas(tableroId), enabled: !!tableroId,
  })
  const { data: todasLasTareas, isLoading: cargandoTareas, isError: errorCargandoTareas } = useQuery({
    queryKey: ['tareas', tableroId], queryFn: () => listarTareas(tableroId),
  })

  const ctx: ContextoTablero = {
    creadorId: tablero?.creador_id ?? -1,
    usuarioId: usuario?.id ?? -1,
  }

  const columnas: Columna[] = (() => {
    if (columnasData && columnasData.length > 0) return columnasData
    const mapa = new Map<number, Columna>()
    todasLasTareas?.forEach(t => {
      if (!mapa.has(t.columna_id))
        mapa.set(t.columna_id, { id: t.columna_id, nombre: `Columna ${t.columna_id}`, orden: t.columna_id, tablero_id: tableroId })
    })
    return Array.from(mapa.values()).sort((a, b) => a.orden - b.orden)
  })()

  // Arrastre: ratón y trackpad con PointerSensor; táctil con TouchSensor con retardo
  // para no interferir con el scroll horizontal de las columnas en móvil.
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
    useSensor(TouchSensor,   { activationConstraint: { delay: 250, tolerance: 8 } }),
  )

  // ── Mutaciones ──────────────────────────────────────────────────────────────

  const moverMut = useMutation({
    mutationFn: ({ tareaId, columnaId }: { tareaId: number; columnaId: number }) =>
      moverTarea(tareaId, columnaId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      setErrorPagina(err instanceof ApiError && err.status === 403
        ? 'No tienes permiso para hacer esto.'
        : 'No se pudo mover la tarea. Inténtalo de nuevo.')
      qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
    },
  })

  async function moverConFlechas(tareaId: number, columnaId: number) {
    await moverMut.mutateAsync({ tareaId, columnaId })
  }

  const crearT = useMutation({
    mutationFn: (d: { titulo: string; columnaId: number }) => {
      // El input[type=date] devuelve "AAAA-MM-DD". El backend necesita
      // RFC 3339 completo. Añadimos T00:00:00 en zona Ecuador (UTC-5).
      const fechaISO = inputFechaLimite
        ? `${inputFechaLimite}T00:00:00-05:00`
        : undefined
      return crearTarea({
        titulo: d.titulo,
        columna_id: d.columnaId,
        contenido: inputContenido,
        prioridad: inputPrioridad || 'media',
        ...(fechaISO ? { fecha_limite: fechaISO } : {}),
      })
    },
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al crear la tarea.'),
  })

  const editarT = useMutation({
    mutationFn: ({ id, datos }: { id: number; datos: { titulo?: string; contenido?: string } }) =>
      actualizarTarea(id, datos),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => {
      setErrorModal(err instanceof ApiError && err.status === 403
        ? 'No tienes permiso para hacer esto.'
        : (err instanceof ApiError ? err.message : 'Error al editar la tarea.'))
    },
  })

  const eliminarT = useMutation({
    mutationFn: (id: number) => eliminarTarea(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      setErrorPagina(err instanceof ApiError && err.status === 403
        ? 'No tienes permiso para hacer esto.'
        : 'No se pudo eliminar la tarea.')
    },
  })

  const cambiarEstadoMut = useMutation({
    mutationFn: ({ id, estado }: { id: number; estado: EstadoTarea }) =>
      cambiarEstadoTarea(id, { estado }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 422)
        setErrorPagina('Ese cambio de estado no está permitido.')
      else if (err instanceof ApiError && err.status === 403)
        setErrorPagina('No tienes permiso para hacer esto.')
      else
        setErrorPagina('No se pudo cambiar el estado.')
    },
  })

  const crearCol = useMutation({
    mutationFn: (nombre: string) => crearColumna(tableroId, { nombre }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['tareas',   tableroId] })
      qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
      setModalColumna(null)
    },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al crear la columna.'),
  })

  const editarCol = useMutation({
    mutationFn: ({ id, nombre }: { id: number; nombre: string }) => actualizarColumna(id, { nombre }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['columnas', tableroId] }); setModalColumna(null) },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al actualizar la columna.'),
  })

  const eliminarCol = useMutation({
    mutationFn: (id: number) => eliminarColumna(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['tareas',   tableroId] })
      qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
      setModalColumna(null)
    },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al eliminar la columna.'),
  })

  async function crearColumnasBasicas() {
    setCreandoBasicas(true)
    const nombres = ['Por hacer', 'En proceso', 'Hecho']
    let errores = 0
    for (const nombre of nombres) {
      try { await crearColumna(tableroId, { nombre }); qc.invalidateQueries({ queryKey: ['columnas', tableroId] }) }
      catch { errores++ }
    }
    setCreandoBasicas(false)
    if (errores > 0) setErrorPagina(`Se crearon algunas columnas, pero ${errores} no se pudieron crear.`)
  }

  // ── Drag & drop (solo puntero, solo columna adyacente) ───────────────────────

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    if (!over || active.id === over.id) return
    const activeId = String(active.id)
    const overId   = String(over.id)
    if (!activeId.startsWith('tarea-')) return

    const tareaId = Number(activeId.slice('tarea-'.length))
    const targetColId = overId.startsWith('columna-')
      ? Number(overId.slice('columna-'.length))
      : overId.startsWith('tarea-')
        ? todasLasTareas?.find(t => t.id === Number(overId.slice('tarea-'.length)))?.columna_id
        : undefined

    if (!targetColId) return

    const tarea = todasLasTareas?.find(t => t.id === tareaId)
    if (!tarea || tarea.columna_id === targetColId) return

    // Solo columna adyacente: rechaza saltos
    const colsOrd = [...columnas].sort((a, b) => a.orden - b.orden)
    const idxActual  = colsOrd.findIndex(c => c.id === tarea.columna_id)
    const idxDestino = colsOrd.findIndex(c => c.id === targetColId)
    if (Math.abs(idxDestino - idxActual) > 1) {
      setErrorPagina('Mueve la tarea una columna a la vez.')
      return
    }

    moverMut.mutate({ tareaId, columnaId: targetColId })
  }

  function abrirCrearTarea(columnaId: number) {
    setInputTitulo(''); setInputContenido(''); setInputFechaLimite('')
    setInputPrioridad('media'); setErrorModal(''); setMostrarAsistente(false)
    setModalTarea({ tipo: 'crear', columnaId })
  }

  if (cargandoTablero) return <div style={{ padding: '2rem', color: '#64748b' }}>Cargando tablero…</div>
  if (errorCargandoTablero) {
    const sinAcceso = detalleErrorTablero instanceof ApiError &&
      [401, 403, 404].includes(detalleErrorTablero.status)
    return (
      <div role="alert" style={{ padding: '2rem', color: '#b91c1c' }}>
        {sinAcceso ? 'No tienes acceso a este tablero.' : 'No pudimos cargar el tablero. Inténtalo de nuevo.'}
      </div>
    )
  }
  if (!tablero) return <div style={{ padding: '2rem', color: '#b91c1c' }}>No tienes acceso a este tablero.</div>

  const esDueno   = esPropietario(ctx)
  const esPrueba  = tablero.plan === 'prueba'
  const puedeCol  = puedeGestionarColumnas(ctx)

  return (
    <div style={{ minHeight: '100dvh', background: 'var(--nb-azul)', display: 'flex', flexDirection: 'column', maxWidth: '100vw', overflowX: 'hidden' }}>

      {/* ── Barra del tablero ── */}
      <nav className="nb-nav-tablero">
        {/* Fila 1: volver · título · Pro (siempre visible) */}
        <div className="nb-nav-fila1">
          <Link to="/tableros" className="nb-btn-barra volver" aria-label="Volver a tableros">←</Link>
          <span className="nb-nav-titulo">{tablero.titulo}</span>

          {/* «Actualizar a Pro»: primario, siempre en fila 1, solo propietario en plan gratuito */}
          {esDueno && esPrueba && (
            <Link
              to={`/tableros/${tableroId}/pago`}
              className="nb-btn-barra"
              style={{ background: 'var(--nb-pro)', borderColor: 'transparent', flexShrink: 0, fontWeight: 700 }}
            >
              ⭐ Actualizar a Pro
            </Link>
          )}
          {esDueno && !esPrueba && (
            <span style={{ fontSize: '0.78rem', color: '#86efac', background: 'rgba(22,163,74,0.2)', border: '1px solid rgba(22,163,74,0.4)', borderRadius: '100px', padding: '0.2rem 0.6rem', whiteSpace: 'nowrap', flexShrink: 0 }}>
              Pro ✓
            </span>
          )}

        </div>

        {/* Fila 2: botones secundarios (solo propietario) */}
        {esDueno && (
          <div className="nb-nav-fila2" style={{ width: '100%' }}>
            <button className="nb-btn-barra col" onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}>
              + Columna
            </button>
            <button className="nb-btn-barra ia"
              onClick={() => { setMostrarAsistente(true); setModalTarea(null); setInputTitulo(''); setInputContenido(''); setInputFechaLimite(''); setInputPrioridad('media'); setErrorModal('') }}>
              ✨ Crear tarea con IA
            </button>
            <Link to={`/tableros/${tableroId}/miembros`} className="nb-btn-barra">
              👥 Miembros
            </Link>
          </div>
        )}
      </nav>

      {/* Estilo escritorio */}
      <style>{`
        @media (min-width: 600px) {
          .nb-nav-tablero { flex-direction: row !important; flex-wrap: wrap; height: auto; min-height: 52px; align-items: center; }
          .nb-nav-fila1 { flex: 1; min-width: 0; }
          .nb-nav-fila2 { width: auto !important; flex-shrink: 0; }
          .nb-btn-barra.ia, .nb-btn-barra.col { flex: none; }
          .nb-escritorio-botones { display: flex !important; gap: 0.5rem; }
        }
      `}</style>

      {/* Alertas */}
      {errorPagina && (
        <div role="alert" style={{ background: '#fef2f2', color: '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem', display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          <span style={{ flex: 1 }}>{errorPagina}</span>
          <button onClick={() => setErrorPagina('')} style={{ background: 'none', border: 'none', cursor: 'pointer', color: '#b91c1c', fontSize: '1rem' }}>✕</button>
        </div>
      )}
      {errorCargandoColumnas && (
        <p role="alert" style={{ background: '#fef2f2', color: '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem' }}>
          No pudimos cargar las columnas. Inténtalo de nuevo.
        </p>
      )}
      {errorCargandoTareas && (
        <p role="alert" style={{ background: '#fef2f2', color: '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem' }}>
          No pudimos cargar las tareas. Inténtalo de nuevo.
        </p>
      )}
      {avisoWS && (
        <div role="status" style={{ background: avisoWS.tipo === 'pago_aprobado' ? '#f0fdf4' : avisoWS.tipo === 'estado_cambiado' ? '#eff6ff' : '#fef2f2', color: avisoWS.tipo === 'pago_aprobado' ? '#15803d' : avisoWS.tipo === 'estado_cambiado' ? '#1d4ed8' : '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem', display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          <span style={{ flex: 1 }}>
            {avisoWS.tipo === 'pago_aprobado'
              ? '✅ ¡Pago aprobado! El tablero ahora es Pro.'
              : avisoWS.tipo === 'pago_rechazado'
                ? '❌ El pago fue rechazado.'
                : `El estado de la tarea #${avisoWS.tareaId} se actualizó.`}
          </span>
          <button onClick={() => setAvisoWS(null)} aria-label="Cerrar aviso" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '1rem' }}>✕</button>
        </div>
      )}

      {/* ── Kanban ── */}
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <div className="nb-kanban">
          {cargandoColumnas && <div style={{ color: 'rgba(255,255,255,0.7)' }}>Cargando columnas…</div>}
          {cargandoTareas && <div style={{ color: 'rgba(255,255,255,0.7)' }}>Cargando tareas…</div>}

          {/* Estado vacío */}
          {!cargandoColumnas && !cargandoTareas && !errorCargandoColumnas && !errorCargandoTareas && columnas.length === 0 && (
            <div className="nb-vacio">
              <h2>Este tablero todavía no tiene columnas</h2>
              {esDueno ? (
                <>
                  <p>Crea las columnas básicas de un tablero Kanban o añade una personalizada.</p>
                  <button className="nb-btn-vacio" onClick={crearColumnasBasicas} disabled={creandoBasicas}>
                    {creandoBasicas ? 'Creando…' : '+ Crear columnas básicas (Por hacer, En proceso, Hecho)'}
                  </button>
                  <button className="nb-btn-vacio secundario"
                    onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}>
                    + Crear una columna
                  </button>
                </>
              ) : (
                <p>El propietario aún no ha creado columnas.</p>
              )}
            </div>
          )}

          {/* Columnas */}
          {columnas.map(col => {
            const tareasCol = (todasLasTareas ?? []).filter(t => t.columna_id === col.id)
            return (
              <ColumnaDroppable key={col.id} id={col.id}>
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem', marginBottom: '0.25rem' }}>
                  <span style={{ fontWeight: 600, fontSize: '0.9rem', flex: 1, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {col.nombre}
                  </span>
                  {puedeCol && (
                    <div style={{ display: 'flex', gap: '0.1rem', flexShrink: 0 }}>
                      <button className="nb-btn-col-accion" title="Renombrar columna"
                        onClick={() => { setInputNombre(col.nombre); setErrorModal(''); setModalColumna({ tipo: 'editar', id: col.id, nombre: col.nombre }) }}>✏️</button>
                      <button className="nb-btn-col-accion peligro" title="Eliminar columna"
                        onClick={() => { setErrorModal(''); setModalColumna({ tipo: 'eliminar', id: col.id }) }}>🗑</button>
                    </div>
                  )}
                </div>

                <SortableContext items={tareasCol.map(t => `tarea-${t.id}`)} strategy={verticalListSortingStrategy}>
                  {tareasCol.map(t => (
                    <TarjetaTarea
                      key={t.id}
                      tarea={t}
                      ctx={ctx}
                      columnas={columnas}
                      onEdit={(t) => { setInputTitulo(t.titulo); setInputContenido(t.contenido ?? ''); setErrorModal(''); setMostrarAsistente(false); setModalTarea({ tipo: 'editar', tarea: t }) }}
                      onDelete={(t) => eliminarT.mutate(t.id)}
                      onEstado={(t, e) => cambiarEstadoMut.mutate({ id: t.id, estado: e })}
                      onMover={moverConFlechas}
                      onComentarios={(t) => setTareaComentarios(t.id)}
                    />
                  ))}
                </SortableContext>
                {!cargandoTareas && !errorCargandoTareas && tareasCol.length === 0 && (
                  <p style={{ color: 'rgba(255,255,255,0.65)', fontSize: '0.8rem', padding: '0.5rem 0' }}>
                    Sin tareas en esta columna.
                  </p>
                )}

                <button className="nb-btn-add-tarea" onClick={() => abrirCrearTarea(col.id)}>
                  + Añadir tarea
                </button>
              </ColumnaDroppable>
            )
          })}

          {/* Tarjeta «+ Añadir columna» al final */}
          {puedeCol && columnas.length > 0 && (
            <div style={{ flexShrink: 0, width: '200px', display: 'flex', alignItems: 'flex-start', paddingTop: '0.25rem' }}>
              <button
                onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}
                style={{ background: 'rgba(255,255,255,0.1)', border: '2px dashed rgba(255,255,255,0.3)', borderRadius: '12px', color: 'rgba(255,255,255,0.8)', cursor: 'pointer', padding: '0.75rem 1rem', fontSize: '0.9rem', fontWeight: 600, width: '100%', minHeight: '72px', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                + Añadir columna
              </button>
            </div>
          )}
        </div>
      </DndContext>

      {/* ── Modal asistente IA ── */}
      {mostrarAsistente && !modalTarea && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setMostrarAsistente(false) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem', fontSize: '1.1rem' }}>✨ Crear tarea con IA</h2>
            {columnas.length === 0 ? (
              <>
                <p style={{ color: '#64748b', fontSize: '0.875rem', marginBottom: '1rem' }}>Primero necesitas al menos una columna.</p>
                {esDueno && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
                    <button className="nb-btn-primario" style={{ width: '100%' }} onClick={() => { setMostrarAsistente(false); crearColumnasBasicas() }}>+ Crear columnas básicas</button>
                    <button className="nb-btn-secundario" style={{ width: '100%' }} onClick={() => { setMostrarAsistente(false); setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}>+ Crear una columna</button>
                  </div>
                )}
                <button className="nb-btn-secundario" style={{ marginTop: '0.75rem', width: '100%' }} onClick={() => setMostrarAsistente(false)}>Cerrar</button>
              </>
            ) : (
              <AsistentePanel
                onSugerencia={(s: SugerenciaIA) => {
                  const colId = s.columna_id && columnas.some(c => c.id === s.columna_id) ? s.columna_id : columnas[0].id
                  setInputTitulo(s.titulo); setInputContenido(s.contenido)
                  if (s.prioridad) setInputPrioridad(s.prioridad)
                  if (s.fecha_limite) setInputFechaLimite(s.fecha_limite)
                  setMostrarAsistente(false); setErrorModal('')
                  setModalTarea({ tipo: 'crear', columnaId: colId })
                }}
                onCerrar={() => setMostrarAsistente(false)}
              />
            )}
          </div>
        </div>
      )}

      {/* ── Modal tarea crear / editar ── */}
      {modalTarea && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModalTarea(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem', fontSize: '1.1rem' }}>
              {modalTarea.tipo === 'crear' ? 'Nueva tarea' : 'Editar tarea'}
            </h2>
            {modalTarea.tipo === 'crear' && !mostrarAsistente && (
              <button className="nb-btn-primario" style={{ width: '100%', background: 'linear-gradient(135deg,var(--nb-ia),var(--nb-acento))', marginBottom: '0.75rem' }}
                onClick={() => setMostrarAsistente(true)}>✨ Usar IA para redactar</button>
            )}
            {modalTarea.tipo === 'crear' && mostrarAsistente && (
              <AsistentePanel
                onSugerencia={(s: SugerenciaIA) => {
                  setInputTitulo(s.titulo); setInputContenido(s.contenido)
                  if (s.prioridad) setInputPrioridad(s.prioridad)
                  if (s.fecha_limite) setInputFechaLimite(s.fecha_limite)
                  setMostrarAsistente(false)
                }}
                onCerrar={() => setMostrarAsistente(false)}
              />
            )}
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            <form onSubmit={e => {
              e.preventDefault()
              const titulo = inputTitulo.trim()
              if (!titulo) { setErrorModal('El título es obligatorio.'); return }
              if (modalTarea.tipo === 'crear') crearT.mutate({ titulo, columnaId: modalTarea.columnaId })
              else editarT.mutate({ id: modalTarea.tarea.id, datos: { titulo, contenido: inputContenido } })
            }} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              <div><label className="nb-label">Título *</label>
                <input className="nb-input" value={inputTitulo} onChange={e => setInputTitulo(e.target.value)} maxLength={150} required /></div>
              <div><label className="nb-label">Contenido</label>
                <textarea className="nb-input" value={inputContenido} onChange={e => setInputContenido(e.target.value)} maxLength={5000} rows={3} style={{ resize: 'vertical' }} /></div>
              {modalTarea.tipo === 'crear' && (
                <>
                  <div><label className="nb-label">Prioridad</label>
                    <select className="nb-input" value={inputPrioridad} onChange={e => setInputPrioridad(e.target.value as PrioridadTarea)}>
                      <option value="baja">🟢 Baja</option>
                      <option value="media">🟡 Media</option>
                      <option value="alta">🔴 Alta</option>
                    </select></div>
                  <div><label className="nb-label">Fecha límite</label>
                    <input type="date" className="nb-input" value={inputFechaLimite} onChange={e => setInputFechaLimite(e.target.value)} />
                    {inputFechaLimite && <p style={{ fontSize: '0.75rem', color: '#64748b', marginTop: '0.25rem' }}>Sugerida por la IA — puedes cambiarla o borrarla.</p>}
                  </div>
                </>
              )}
              <div className="nb-acciones-modal">
                <button type="button" className="nb-btn-secundario" onClick={() => setModalTarea(null)}>Cancelar</button>
                <button type="submit" className="nb-btn-primario" disabled={crearT.isPending || editarT.isPending}>
                  {crearT.isPending || editarT.isPending ? 'Guardando…' : 'Guardar'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* ── Modal columna crear / editar ── */}
      {(modalColumna === 'crear' || (modalColumna && typeof modalColumna === 'object' && modalColumna.tipo === 'editar')) && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModalColumna(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem', fontSize: '1.1rem' }}>
              {modalColumna === 'crear' ? 'Nueva columna' : 'Renombrar columna'}
            </h2>
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            <input className="nb-input" value={inputNombre} onChange={e => setInputNombre(e.target.value)} placeholder="Nombre de la columna" maxLength={100} style={{ marginBottom: '1rem' }} />
            <div className="nb-acciones-modal">
              <button className="nb-btn-secundario" onClick={() => setModalColumna(null)}>Cancelar</button>
              <button className="nb-btn-primario" disabled={crearCol.isPending || editarCol.isPending}
                onClick={() => {
                  if (!inputNombre.trim()) { setErrorModal('El nombre es obligatorio.'); return }
                  if (modalColumna === 'crear') crearCol.mutate(inputNombre.trim())
                  else if (typeof modalColumna === 'object' && modalColumna.tipo === 'editar')
                    editarCol.mutate({ id: modalColumna.id, nombre: inputNombre.trim() })
                }}>
                {crearCol.isPending || editarCol.isPending ? 'Guardando…' : 'Guardar'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* ── Modal eliminar columna ── */}
      {modalColumna && typeof modalColumna === 'object' && modalColumna.tipo === 'eliminar' && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModalColumna(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '0.75rem', fontSize: '1.1rem' }}>Eliminar columna</h2>
            <p style={{ color: '#475569', marginBottom: '1rem' }}>Se eliminarán también las tareas de esta columna. Esta acción no se puede deshacer.</p>
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            <div className="nb-acciones-modal">
              <button className="nb-btn-secundario" onClick={() => setModalColumna(null)}>Cancelar</button>
              <button className="nb-btn-peligro" disabled={eliminarCol.isPending}
                onClick={() => eliminarCol.mutate((modalColumna as { tipo: 'eliminar'; id: number }).id)}>
                {eliminarCol.isPending ? 'Eliminando…' : 'Sí, eliminar'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* ── Panel comentarios ── */}
      {tareaComentarios !== null && (
        <ComentariosPanel tareaId={tareaComentarios} onCerrar={() => setTareaComentarios(null)} />
      )}
    </div>
  )
}
