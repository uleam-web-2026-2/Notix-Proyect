import { useState, type ReactNode } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  DndContext, type DragEndEvent, closestCenter,
  PointerSensor, useSensor, useSensors, useDroppable,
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
import type { Tarea, EstadoTarea, AvisoWS } from '@/types/api'
import type { SugerenciaIA } from '@/api/ia'

type EstadoEtiqueta = { texto: string; color: string }

function etiquetaEstado(e: EstadoTarea): EstadoEtiqueta {
  if (e === 'en_proceso') return { texto: 'En proceso', color: '#2563eb' }
  if (e === 'completado') return { texto: 'Completado', color: '#16a34a' }
  return { texto: 'Pendiente', color: '#d97706' }
}

function etiquetaPrioridad(p: string) {
  if (p === 'alta') return '🔴'
  if (p === 'media') return '🟡'
  return '🟢'
}

function ColumnaDroppable({ id, children }: { id: number; children: ReactNode }) {
  const { setNodeRef, isOver } = useDroppable({ id: `columna-${id}` })
  return (
    <div ref={setNodeRef} style={{ background: isOver ? '#dbeafe' : '#f1f5f9', borderRadius: '12px', width: '280px', flexShrink: 0, padding: '0.75rem', display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
      {children}
    </div>
  )
}

function TarjetaTarea({ tarea, esDueno, onEdit, onDelete, onEstado, onComentarios }: {
  tarea: Tarea
  esDueno: boolean
  onEdit: (t: Tarea) => void
  onDelete: (t: Tarea) => void
  onEstado: (t: Tarea, estado: EstadoTarea) => void
  onComentarios: (t: Tarea) => void
}) {
  const usuario = obtenerUsuario()
  const puedeEditar = esDueno || tarea.creador_id === usuario?.id
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: `tarea-${tarea.id}`,
    disabled: !puedeEditar,
  })
  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }
  const { texto, color } = etiquetaEstado(tarea.estado)
  return (
    <div ref={setNodeRef} style={{ ...style, background: 'white', borderRadius: '8px', padding: '0.75rem', boxShadow: '0 1px 3px rgba(0,0,0,0.1)', userSelect: 'none' }}>
      <div {...attributes} {...listeners} style={{ cursor: puedeEditar ? 'grab' : 'default', marginBottom: '0.4rem' }}>
        <span style={{ fontSize: '0.75rem' }}>{etiquetaPrioridad(tarea.prioridad)}</span>
        <span style={{ fontWeight: 500, fontSize: '0.9rem', marginLeft: '0.25rem' }}>{tarea.titulo}</span>
      </div>
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginTop: '0.4rem' }}>
        <span style={{ fontSize: '0.7rem', background: `${color}15`, color, padding: '0.125rem 0.4rem', borderRadius: '100px' }}>{texto}</span>
        {puedeEditar && (
          <div style={{ marginLeft: 'auto', display: 'flex', gap: '0.25rem' }}>
            <button onClick={() => onComentarios(tarea)} title="Comentarios" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#64748b' }}>💬</button>
            <button onClick={() => onEdit(tarea)} title="Editar" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#64748b' }}>✏️</button>
            {esDueno && tarea.estado !== 'en_proceso' && (
              <button onClick={() => onEstado(tarea, 'en_proceso')} title="Iniciar" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#2563eb' }}>▶</button>
            )}
            {esDueno && tarea.estado === 'en_proceso' && (
              <button onClick={() => onEstado(tarea, 'completado')} title="Completar" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#16a34a' }}>✓</button>
            )}
            <button onClick={() => onDelete(tarea)} title="Eliminar" style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#dc2626' }}>🗑</button>
          </div>
        )}
      </div>
    </div>
  )
}

export default function TableroPage() {
  const { id } = useParams<{ id: string }>()
  const tableroId = Number(id)
  const qc = useQueryClient()
  const usuario = obtenerUsuario()

  const [errorPagina, setErrorPagina] = useState('')
  const [avisoWS, setAvisoWS] = useState<'pago_aprobado' | 'pago_rechazado' | ''>('')
  const [modalTarea, setModalTarea] = useState<null | { tipo: 'crear'; columnaId: number } | { tipo: 'editar'; tarea: Tarea }>(null)
  const [modalColumna, setModalColumna] = useState<null | 'crear' | { tipo: 'editar'; id: number; nombre: string } | { tipo: 'eliminar'; id: number }>(null)
  const [inputNombre, setInputNombre] = useState('')
  const [inputTitulo, setInputTitulo] = useState('')
  const [inputContenido, setInputContenido] = useState('')
  const [inputFechaLimite, setInputFechaLimite] = useState('')
  const [inputPrioridad, setInputPrioridad] = useState('media')
  const [errorModal, setErrorModal] = useState('')
  const [mostrarAsistente, setMostrarAsistente] = useState(false)
  const [tareaComentarios, setTareaComentarios] = useState<number | null>(null)

  // WebSocket: escucha avisos de estado y de pago para este tablero.
  useWebSocket({
    onAviso: (a: AvisoWS) => {
      if (a.id === tableroId) {
        qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
        qc.invalidateQueries({ queryKey: ['tablero', tableroId] })
        if (a.tipo === 'pago_aprobado') setAvisoWS('pago_aprobado')
        else if (a.tipo === 'pago_rechazado') setAvisoWS('pago_rechazado')
      } else if (a.tipo === 'estado_cambiado') {
        // Puede ser una tarea de este tablero aunque el id sea de la tarea.
        qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
      }
    },
  })

  const { data: tablero, isLoading: cargandoTablero } = useQuery({ queryKey: ['tablero', tableroId], queryFn: () => getTablero(tableroId) })
  const { data: columnasData } = useQuery({ queryKey: ['columnas', tableroId], queryFn: () => listarColumnas(tableroId), enabled: !!tableroId })
  const { data: todasLasTareas, isLoading: cargandoTareas } = useQuery({ queryKey: ['tareas', tableroId], queryFn: () => listarTareas(tableroId) })

  const esDueno = tablero?.creador_id === usuario?.id

  // Usa las columnas reales del backend; si aún no llegaron, infiere desde tareas.
  const columnas = (() => {
    if (columnasData && columnasData.length > 0) return columnasData
    const mapa = new Map<number, { id: number; nombre: string; orden: number }>()
    todasLasTareas?.forEach(t => {
      if (!mapa.has(t.columna_id)) mapa.set(t.columna_id, { id: t.columna_id, nombre: `Columna ${t.columna_id}`, orden: t.columna_id })
    })
    return Array.from(mapa.values()).sort((a, b) => a.orden - b.orden)
  })()

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }))

  const mover = useMutation({
    mutationFn: ({ tareaId, columnaId }: { tareaId: number; columnaId: number }) => moverTarea(tareaId, columnaId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 403)
        setErrorPagina('No tienes permiso para mover esta tarea.')
      else setErrorPagina('No se pudo mover la tarea.')
      qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
    },
  })

  const crearT = useMutation({
    mutationFn: (d: { titulo: string; columnaId: number }) => crearTarea({ titulo: d.titulo, columna_id: d.columnaId, contenido: inputContenido }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al crear la tarea.'),
  })

  const editarT = useMutation({
    mutationFn: ({ id, datos }: { id: number; datos: { titulo?: string; contenido?: string } }) => actualizarTarea(id, datos),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => {
      if (err instanceof ApiError && err.status === 403) setErrorModal('No tienes permiso para editar esta tarea.')
      else setErrorModal(err instanceof ApiError ? err.message : 'Error al editar la tarea.')
    },
  })

  const eliminarT = useMutation({
    mutationFn: (id: number) => eliminarTarea(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 403)
        setErrorPagina('No tienes permiso para eliminar esta tarea.')
    },
  })

  const cambiarEstado = useMutation({
    mutationFn: ({ id, estado, columnaId }: { id: number; estado: EstadoTarea; columnaId: number }) => cambiarEstadoTarea(id, { estado, columna_id: columnaId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 403)
        setErrorPagina('Solo el propietario del tablero puede cambiar el estado.')
    },
  })

  const crearCol = useMutation({
    mutationFn: (nombre: string) => crearColumna(tableroId, { nombre }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
      qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
      setModalColumna(null)
    },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al crear la columna.'),
  })

  const editarCol = useMutation({
    mutationFn: ({ id, nombre }: { id: number; nombre: string }) => actualizarColumna(id, { nombre }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
      setModalColumna(null)
    },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al actualizar la columna.'),
  })

  const eliminarCol = useMutation({
    mutationFn: (id: number) => eliminarColumna(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
      qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
      setModalColumna(null)
    },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al eliminar la columna.'),
  })

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    if (!over || active.id === over.id) return
    const activeId = String(active.id)
    const overId = String(over.id)
    if (!activeId.startsWith('tarea-')) return
    const tareaId = Number(activeId.slice('tarea-'.length))
    const targetColId = overId.startsWith('columna-')
      ? Number(overId.slice('columna-'.length))
      : overId.startsWith('tarea-')
        ? todasLasTareas?.find(t => t.id === Number(overId.slice('tarea-'.length)))?.columna_id
        : undefined
    if (!targetColId || todasLasTareas?.find(t => t.id === tareaId)?.columna_id === targetColId) return
    mover.mutate({ tareaId, columnaId: targetColId })
  }

  function columnaParaEstado(estado: EstadoTarea) {
    const ordenadas = [...columnas].sort((a, b) => a.orden - b.orden)
    if (ordenadas.length === 0) return undefined
    const indice = estado === 'pendiente' ? 0 : estado === 'en_proceso' ? 1 : 2
    return ordenadas[Math.min(indice, ordenadas.length - 1)]?.id
  }

  if (cargandoTablero) return <div style={{ padding: '2rem', color: '#64748b' }}>Cargando tablero…</div>
  if (!tablero) return <div style={{ padding: '2rem', color: '#b91c1c' }}>No tienes acceso a este tablero.</div>

  return (
    <div style={{ minHeight: '100vh', background: '#1e3a8a' }}>
      {/* Barra del tablero */}
      <nav style={{ background: 'rgba(0,0,0,0.3)', padding: '0 1.5rem', height: '52px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to="/tableros" style={{ color: 'rgba(255,255,255,0.7)', fontSize: '0.875rem' }}>← Tableros</Link>
        <span style={{ color: 'white', fontWeight: 600 }}>{tablero.titulo}</span>
        {esDueno && (
          <Link to={`/tableros/${tableroId}/miembros`}
            style={{ background: 'rgba(255,255,255,0.15)', color: 'white', borderRadius: '6px', padding: '0.375rem 0.75rem', fontSize: '0.875rem' }}>
            Miembros
          </Link>
        )}
        {esDueno && (
          <button onClick={() => { setMostrarAsistente(true); setModalTarea(null); setInputTitulo(''); setInputContenido(''); setInputFechaLimite(''); setInputPrioridad('media'); setErrorModal('') }}
            style={{ background: 'linear-gradient(135deg, #7c3aed, #2563eb)', color: 'white', border: 'none', borderRadius: '6px', padding: '0.375rem 0.875rem', cursor: 'pointer', fontSize: '0.875rem', fontWeight: 600 }}>
            ✨ Crear tarea con IA
          </button>
        )}
        {esDueno && (
          <button onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}
            style={{ marginLeft: 'auto', background: 'rgba(255,255,255,0.15)', color: 'white', border: '1px solid rgba(255,255,255,0.3)', borderRadius: '6px', padding: '0.375rem 0.75rem', cursor: 'pointer', fontSize: '0.875rem' }}>
            + Columna
          </button>
        )}
        {esDueno && (
          <Link to={`/tableros/${tableroId}/pago`}
            style={{ background: tablero.plan === 'prueba' ? '#d97706' : '#16a34a', color: 'white', borderRadius: '6px', padding: '0.375rem 0.75rem', fontSize: '0.75rem', fontWeight: 600 }}>
            {tablero.plan === 'prueba' ? 'Actualizar a Pro' : 'Plan Pro ✓'}
          </Link>
        )}
      </nav>

      {errorPagina && (
        <div role="alert" style={{ background: '#fef2f2', color: '#b91c1c', padding: '0.75rem 1.5rem', fontSize: '0.875rem' }}>
          {errorPagina}
          <button onClick={() => setErrorPagina('')} style={{ marginLeft: '1rem', background: 'none', border: 'none', cursor: 'pointer', color: '#b91c1c' }}>✕</button>
        </div>
      )}

      {avisoWS && (
        <div role="status" style={{ background: avisoWS === 'pago_aprobado' ? '#f0fdf4' : '#fef2f2', color: avisoWS === 'pago_aprobado' ? '#15803d' : '#b91c1c', padding: '0.75rem 1.5rem', fontSize: '0.875rem' }}>
          {avisoWS === 'pago_aprobado' ? '✅ ¡Pago aprobado! El tablero ahora es Pro.' : '❌ El pago fue rechazado.'}
          {' '}<span style={{ fontSize: '0.75rem', color: '#94a3b8', marginLeft: '0.5rem' }}>(sin recargar)</span>
          <button onClick={() => setAvisoWS('')} style={{ marginLeft: '1rem', background: 'none', border: 'none', cursor: 'pointer' }}>✕</button>
        </div>
      )}

      {/* Panel asistente IA desde la barra — sin necesidad de abrir un modal */}
      {mostrarAsistente && !modalTarea && (
        <div style={{ background: 'rgba(0,0,0,0.5)', position: 'fixed', inset: 0, display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50 }}>
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', width: '100%', maxWidth: '420px' }}>
            <h2 style={{ fontWeight: 700, marginBottom: '1rem' }}>✨ Crear tarea con IA</h2>
            {columnas.length === 0 && (
              <p style={{ color: '#64748b', fontSize: '0.875rem', marginBottom: '0.75rem' }}>Crea al menos una columna antes de usar el asistente.</p>
            )}
            {columnas.length > 0 && (
              <AsistentePanel
                onSugerencia={(s: SugerenciaIA) => {
                  const colId = s.columna_id && columnas.some(c => c.id === s.columna_id)
                    ? s.columna_id
                    : columnas[0].id
                  setInputTitulo(s.titulo)
                  setInputContenido(s.contenido)
                  setMostrarAsistente(false)
                  setErrorModal('')
                  setModalTarea({ tipo: 'crear', columnaId: colId })
                }}
                onCerrar={() => { setMostrarAsistente(false) }}
              />
            )}
            {columnas.length === 0 && (
              <button onClick={() => { setMostrarAsistente(false) }} style={{ background: 'none', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer' }}>Cerrar</button>
            )}
          </div>
        </div>
      )}

      {/* Tablero Kanban */}
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <div style={{ display: 'flex', gap: '1rem', padding: '1.5rem', overflowX: 'auto', minHeight: 'calc(100vh - 52px)' }}>
          {cargandoTareas && <div style={{ color: 'rgba(255,255,255,0.7)' }}>Cargando tareas…</div>}
          {!cargandoTareas && columnas.length === 0 && (
            <div style={{ color: 'rgba(255,255,255,0.7)', alignSelf: 'flex-start' }}>
              {esDueno ? 'Crea la primera columna con el botón «+ Columna».' : 'Este tablero no tiene tareas aún.'}
            </div>
          )}
          {columnas.map(col => {
            const tareasCol = (todasLasTareas ?? []).filter(t => t.columna_id === col.id)
            return (
              <ColumnaDroppable key={col.id} id={col.id}>
                <div style={{ display: 'flex', alignItems: 'center', marginBottom: '0.25rem' }}>
                  <span style={{ fontWeight: 600, fontSize: '0.9rem', flex: 1 }}>{col.nombre}</span>
                  {esDueno && (
                    <div style={{ display: 'flex', gap: '0.25rem' }}>
                      <button onClick={() => { setInputNombre(col.nombre); setErrorModal(''); setModalColumna({ tipo: 'editar', id: col.id, nombre: col.nombre }) }} style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#64748b' }} title="Renombrar">✏️</button>
                      <button onClick={() => { setErrorModal(''); setModalColumna({ tipo: 'eliminar', id: col.id }) }} style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '0.75rem', color: '#dc2626' }} title="Eliminar columna">🗑</button>
                    </div>
                  )}
                </div>
                <SortableContext items={tareasCol.map(t => `tarea-${t.id}`)} strategy={verticalListSortingStrategy}>
                  {tareasCol.map(t => (
                    <TarjetaTarea key={t.id} tarea={t} esDueno={esDueno ?? false}
                      onEdit={(t) => { setInputTitulo(t.titulo); setInputContenido(t.contenido ?? ''); setErrorModal(''); setModalTarea({ tipo: 'editar', tarea: t }) }}
                      onDelete={(t) => eliminarT.mutate(t.id)}
                      onEstado={(t, e) => {
                        const columnaId = columnaParaEstado(e)
                        if (columnaId) cambiarEstado.mutate({ id: t.id, estado: e, columnaId })
                      }}
                      onComentarios={(t) => setTareaComentarios(t.id)}
                    />
                  ))}
                </SortableContext>
                <button onClick={() => { setInputTitulo(''); setInputContenido(''); setInputFechaLimite(''); setInputPrioridad('media'); setErrorModal(''); setModalTarea({ tipo: 'crear', columnaId: col.id }) }}
                  style={{ background: 'rgba(0,0,0,0.05)', border: '1px dashed #94a3b8', borderRadius: '6px', padding: '0.5rem', cursor: 'pointer', color: '#64748b', fontSize: '0.875rem' }}>
                  + Añadir tarea
                </button>
              </ColumnaDroppable>
            )
          })}
        </div>
      </DndContext>

      {/* Modales de tarea */}
      {modalTarea && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50 }}>
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', width: '100%', maxWidth: '400px' }}>
            <h2 style={{ fontWeight: 700, marginBottom: '1rem' }}>{modalTarea.tipo === 'crear' ? 'Nueva tarea' : 'Editar tarea'}</h2>
            {modalTarea.tipo === 'crear' && !mostrarAsistente && (
              <button onClick={() => setMostrarAsistente(true)} style={{ background: '#eff6ff', border: '1px solid #bfdbfe', color: '#1e40af', borderRadius: '6px', padding: '0.5rem', fontSize: '0.875rem', cursor: 'pointer', marginBottom: '0.75rem', width: '100%' }}>
                ✨ Crear con IA
              </button>
            )}
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            {modalTarea.tipo === 'crear' && mostrarAsistente && (
              <AsistentePanel
                onSugerencia={(s: SugerenciaIA) => {
                  setInputTitulo(s.titulo)
                  setInputContenido(s.contenido)
                  setMostrarAsistente(false)
                }}
                onCerrar={() => setMostrarAsistente(false)}
              />
            )}
            <form onSubmit={e => {
              e.preventDefault()
              const titulo = inputTitulo.trim()
              if (!titulo) { setErrorModal('El título es obligatorio.'); return }
              if (modalTarea.tipo === 'crear') crearT.mutate({ titulo, columnaId: modalTarea.columnaId })
              else editarT.mutate({ id: modalTarea.tarea.id, datos: { titulo, contenido: inputContenido } })
            }} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              <div>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Título *</label>
                <input value={inputTitulo} onChange={e => setInputTitulo(e.target.value)} maxLength={150} required
                  style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem' }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Contenido</label>
                <textarea value={inputContenido} onChange={e => setInputContenido(e.target.value)} maxLength={5000} rows={3}
                  style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', resize: 'vertical' }} />
              </div>
              {modalTarea.tipo === 'crear' && (
                <>
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Prioridad</label>
                    <select value={inputPrioridad} onChange={e => setInputPrioridad(e.target.value)}
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem' }}>
                      <option value="baja">🟢 Baja</option>
                      <option value="media">🟡 Media</option>
                      <option value="alta">🔴 Alta</option>
                    </select>
                  </div>
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Fecha límite</label>
                    <input type="date" value={inputFechaLimite} onChange={e => setInputFechaLimite(e.target.value)}
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem' }} />
                    {inputFechaLimite && (
                      <p style={{ fontSize: '0.75rem', color: '#64748b', marginTop: '0.25rem' }}>
                        Sugerida por la IA — puedes cambiarla o borrarla.
                      </p>
                    )}
                  </div>
                </>
              )}
              <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end' }}>
                <button onClick={() => setModalTarea(null)} style={{ background: 'none', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer' }}>Cancelar</button>
                <button type="submit"
                  disabled={crearT.isPending || editarT.isPending}
                  style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer', fontWeight: 600 }}>
                  {crearT.isPending || editarT.isPending ? 'Guardando…' : 'Guardar'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal columna crear/editar */}
      {(modalColumna === 'crear' || (modalColumna && typeof modalColumna === 'object' && modalColumna.tipo === 'editar')) && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50 }}>
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', width: '100%', maxWidth: '360px' }}>
            <h2 style={{ fontWeight: 700, marginBottom: '1rem' }}>{modalColumna === 'crear' ? 'Nueva columna' : 'Renombrar columna'}</h2>
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            <input value={inputNombre} onChange={e => setInputNombre(e.target.value)} placeholder="Nombre de la columna" maxLength={100}
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', marginBottom: '0.75rem' }} />
            <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end' }}>
              <button onClick={() => setModalColumna(null)} style={{ background: 'none', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer' }}>Cancelar</button>
              <button
                onClick={() => {
                  if (!inputNombre.trim()) { setErrorModal('El nombre es obligatorio.'); return }
                  if (modalColumna === 'crear') crearCol.mutate(inputNombre.trim())
                  else if (typeof modalColumna === 'object' && modalColumna.tipo === 'editar')
                    editarCol.mutate({ id: modalColumna.id, nombre: inputNombre.trim() })
                }}
                disabled={crearCol.isPending || editarCol.isPending}
                style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer', fontWeight: 600 }}>
                {crearCol.isPending || editarCol.isPending ? 'Guardando…' : 'Guardar'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Modal eliminar columna */}
      {modalColumna && typeof modalColumna === 'object' && modalColumna.tipo === 'eliminar' && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 50 }}>
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', width: '100%', maxWidth: '360px' }}>
            <h2 style={{ fontWeight: 700, marginBottom: '0.75rem' }}>Eliminar columna</h2>
            <p style={{ color: '#475569', marginBottom: '1rem' }}>Se eliminarán también las tareas de esta columna.</p>
            {errorModal && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>}
            <div style={{ display: 'flex', gap: '0.5rem', justifyContent: 'flex-end' }}>
              <button onClick={() => setModalColumna(null)} style={{ background: 'none', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer' }}>Cancelar</button>
              <button onClick={() => eliminarCol.mutate(modalColumna.id)} disabled={eliminarCol.isPending}
                style={{ background: '#dc2626', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer', fontWeight: 600 }}>
                {eliminarCol.isPending ? 'Eliminando…' : 'Sí, eliminar'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Panel de comentarios lateral */}
      {tareaComentarios !== null && (
        <ComentariosPanel tareaId={tareaComentarios} onCerrar={() => setTareaComentarios(null)} />
      )}
    </div>
  )
}
