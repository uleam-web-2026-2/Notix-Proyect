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
import type { Tarea, EstadoTarea, AvisoWS, PrioridadTarea } from '@/types/api'
import type { SugerenciaIA } from '@/api/ia'

// ── helpers ──────────────────────────────────────────────────────────────────

function estadoTexto(e: EstadoTarea) {
  if (e === 'en_proceso') return { texto: 'En proceso', color: '#2563eb' }
  if (e === 'completado')  return { texto: 'Completado',  color: '#16a34a' }
  return                          { texto: 'Pendiente',   color: '#d97706' }
}
function prioridadTexto(p: string) {
  if (p === 'alta')  return { icono: '🔴', texto: 'Alta' }
  if (p === 'media') return { icono: '🟡', texto: 'Media' }
  return                    { icono: '🟢', texto: 'Baja' }
}

// ── Menú flotante ─────────────────────────────────────────────────────────────

function MenuFlotante({ items, onCerrar }: {
  items: { label: string; peligro?: boolean; onClick: () => void }[]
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
        <button key={it.label} className={it.peligro ? 'peligro' : ''} onClick={() => { it.onClick(); onCerrar() }}>
          {it.label}
        </button>
      ))}
    </div>
  )
}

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

function TarjetaTarea({ tarea, esDueno, columnas, onEdit, onDelete, onEstado, onMover, onComentarios }: {
  tarea: Tarea
  esDueno: boolean
  columnas: { id: number; nombre: string }[]
  onEdit: (t: Tarea) => void
  onDelete: (t: Tarea) => void
  onEstado: (t: Tarea, e: EstadoTarea) => void
  onMover: (tareaId: number, columnaId: number) => void
  onComentarios: (t: Tarea) => void
}) {
  const usuario = obtenerUsuario()
  const puedeEditar = esDueno || tarea.creador_id === usuario?.id
  const [menuAbierto, setMenuAbierto] = useState(false)

  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: `tarea-${tarea.id}`,
    disabled: !puedeEditar,
  })
  const dragStyle = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }

  const { texto: estTexto, color: estColor } = estadoTexto(tarea.estado)
  const { icono: priIcono, texto: priTexto } = prioridadTexto(tarea.prioridad)

  // Acciones del menú ⋯
  const items = [
    { label: '💬 Comentarios', onClick: () => onComentarios(tarea) },
    ...(puedeEditar ? [{ label: '✏️ Editar', onClick: () => onEdit(tarea) }] : []),
    // Mover a columna (solo propietario; filtra la columna actual)
    ...columnas
      .filter(c => c.id !== tarea.columna_id)
      .map(c => ({ label: `→ Mover a ${c.nombre}`, onClick: () => onMover(tarea.id, c.id) })),
    // Cambiar estado (solo propietario)
    ...(esDueno
      ? tarea.estado === 'pendiente'
        ? [{ label: '▶ Iniciar (en proceso)', onClick: () => onEstado(tarea, 'en_proceso') }]
        : tarea.estado === 'en_proceso'
          ? [
              { label: '⏸ Pausar (pendiente)',   onClick: () => onEstado(tarea, 'pendiente') },
              { label: '✓ Completar',             onClick: () => onEstado(tarea, 'completado') },
            ]
          : [{ label: '↩ Reabrir (en proceso)',  onClick: () => onEstado(tarea, 'en_proceso') }]
      : []),
    ...(puedeEditar ? [{ label: '🗑 Eliminar', peligro: true, onClick: () => onDelete(tarea) }] : []),
  ]

  return (
    <div ref={setNodeRef} style={dragStyle} className="nb-tarea">
      {/* Área de arrastre: solo el título */}
      <p
        {...(puedeEditar ? { ...attributes, ...listeners } : {})}
        className="nb-tarea-titulo"
        style={{ cursor: puedeEditar ? 'grab' : 'default' }}
      >
        {tarea.titulo}
      </p>
      <div className="nb-tarea-meta">
        {/* Estado siempre en texto */}
        <span className="nb-badge" style={{ background: `${estColor}18`, color: estColor }}>
          {estTexto}
        </span>
        {/* Prioridad como texto, no solo color */}
        <span className="nb-badge" style={{ background: '#f1f5f9', color: '#475569' }}>
          {priIcono} {priTexto}
        </span>
        {/* Botón ⋯ de 44 × 44 px táctil */}
        <div className="nb-tarea-mas">
          <button
            className="nb-btn-mas"
            aria-label="Opciones de la tarea"
            onClick={() => setMenuAbierto(v => !v)}
          >
            ⋯
          </button>
          {menuAbierto && (
            <MenuFlotante items={items} onCerrar={() => setMenuAbierto(false)} />
          )}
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

  // Estados de UI
  const [errorPagina, setErrorPagina]   = useState('')
  const [avisoWS, setAvisoWS]           = useState<'pago_aprobado' | 'pago_rechazado' | ''>('')
  const [menuBarra, setMenuBarra]       = useState(false)
  const [modalTarea, setModalTarea]     = useState<null | { tipo: 'crear'; columnaId: number } | { tipo: 'editar'; tarea: Tarea }>(null)
  const [modalColumna, setModalColumna] = useState<null | 'crear' | { tipo: 'editar'; id: number; nombre: string } | { tipo: 'eliminar'; id: number }>(null)
  const [inputNombre,     setInputNombre]     = useState('')
  const [inputTitulo,     setInputTitulo]     = useState('')
  const [inputContenido,  setInputContenido]  = useState('')
  const [inputFechaLimite, setInputFechaLimite] = useState('')
  const [inputPrioridad,  setInputPrioridad]  = useState<PrioridadTarea>('media')
  const [errorModal,      setErrorModal]      = useState('')
  const [mostrarAsistente, setMostrarAsistente] = useState(false)
  const [tareaComentarios, setTareaComentarios] = useState<number | null>(null)
  const [creandoBasicas, setCreandoBasicas]   = useState(false)

  // WebSocket
  useWebSocket({
    onAviso: (a: AvisoWS) => {
      if (a.id === tableroId) {
        qc.invalidateQueries({ queryKey: ['tareas',   tableroId] })
        qc.invalidateQueries({ queryKey: ['tablero',  tableroId] })
        if (a.tipo === 'pago_aprobado')   setAvisoWS('pago_aprobado')
        else if (a.tipo === 'pago_rechazado') setAvisoWS('pago_rechazado')
      } else if (a.tipo === 'estado_cambiado') {
        qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
      }
    },
  })

  const { data: tablero, isLoading: cargandoTablero } = useQuery({
    queryKey: ['tablero', tableroId], queryFn: () => getTablero(tableroId),
  })
  const { data: columnasData } = useQuery({
    queryKey: ['columnas', tableroId], queryFn: () => listarColumnas(tableroId), enabled: !!tableroId,
  })
  const { data: todasLasTareas, isLoading: cargandoTareas } = useQuery({
    queryKey: ['tareas', tableroId], queryFn: () => listarTareas(tableroId),
  })

  const esDueno = tablero?.creador_id === usuario?.id

  const columnas = (() => {
    if (columnasData && columnasData.length > 0) return columnasData
    const mapa = new Map<number, { id: number; nombre: string; orden: number }>()
    todasLasTareas?.forEach(t => {
      if (!mapa.has(t.columna_id)) mapa.set(t.columna_id, { id: t.columna_id, nombre: `Columna ${t.columna_id}`, orden: t.columna_id })
    })
    return Array.from(mapa.values()).sort((a, b) => a.orden - b.orden)
  })()

  // Sensor táctil con retardo para no interferir con scroll horizontal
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
        ? 'No tienes permiso para mover esta tarea.'
        : 'No se pudo mover la tarea.')
      qc.invalidateQueries({ queryKey: ['tareas', tableroId] })
    },
  })

  const crearT = useMutation({
    mutationFn: (d: { titulo: string; columnaId: number }) => crearTarea({
      titulo: d.titulo,
      columna_id: d.columnaId,
      contenido: inputContenido,
      prioridad: inputPrioridad || 'media',
      ...(inputFechaLimite ? { fecha_limite: inputFechaLimite } : {}),
    }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => setErrorModal(err instanceof ApiError ? err.message : 'Error al crear la tarea.'),
  })

  const editarT = useMutation({
    mutationFn: ({ id, datos }: { id: number; datos: { titulo?: string; contenido?: string } }) =>
      actualizarTarea(id, datos),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tareas', tableroId] }); setModalTarea(null) },
    onError: (err) => {
      setErrorModal(err instanceof ApiError && err.status === 403
        ? 'No tienes permiso para editar esta tarea.'
        : (err instanceof ApiError ? err.message : 'Error al editar la tarea.'))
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
    mutationFn: ({ id, estado, columnaId }: { id: number; estado: EstadoTarea; columnaId: number }) =>
      cambiarEstadoTarea(id, { estado, columna_id: columnaId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tareas', tableroId] }),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 403)
        setErrorPagina('Solo el propietario del tablero puede cambiar el estado.')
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

  // ── Crear columnas básicas ───────────────────────────────────────────────────

  async function crearColumnasBasicas() {
    setCreandoBasicas(true)
    const nombres = ['Por hacer', 'En proceso', 'Hecho']
    let errores = 0
    for (const nombre of nombres) {
      try {
        await crearColumna(tableroId, { nombre }).then(() => {
          qc.invalidateQueries({ queryKey: ['columnas', tableroId] })
        })
      } catch { errores++ }
    }
    setCreandoBasicas(false)
    if (errores > 0)
      setErrorPagina(`Se crearon algunas columnas, pero ${errores} no se pudieron crear.`)
  }

  // ── Drag & drop ─────────────────────────────────────────────────────────────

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
    if (!targetColId || todasLasTareas?.find(t => t.id === tareaId)?.columna_id === targetColId) return
    moverMut.mutate({ tareaId, columnaId: targetColId })
  }

  function columnaParaEstado(estado: EstadoTarea) {
    const ord = [...columnas].sort((a, b) => a.orden - b.orden)
    if (ord.length === 0) return undefined
    const idx = estado === 'pendiente' ? 0 : estado === 'en_proceso' ? 1 : 2
    return ord[Math.min(idx, ord.length - 1)]?.id
  }

  // ── Helpers de UI ────────────────────────────────────────────────────────────

  function abrirCrearTarea(columnaId: number) {
    setInputTitulo(''); setInputContenido(''); setInputFechaLimite('')
    setInputPrioridad('media'); setErrorModal(''); setMostrarAsistente(false)
    setModalTarea({ tipo: 'crear', columnaId })
  }

  function abrirIADesdeBarraSiHayColumnas() {
    if (columnas.length === 0) {
      setMostrarAsistente(true); setModalTarea(null)
      setInputTitulo(''); setInputContenido('')
      setInputFechaLimite(''); setInputPrioridad('media'); setErrorModal('')
    } else {
      setMostrarAsistente(true); setModalTarea(null)
      setInputTitulo(''); setInputContenido('')
      setInputFechaLimite(''); setInputPrioridad('media'); setErrorModal('')
    }
  }

  // ── Render ───────────────────────────────────────────────────────────────────

  if (cargandoTablero) return <div style={{ padding: '2rem', color: '#64748b' }}>Cargando tablero…</div>
  if (!tablero) return <div style={{ padding: '2rem', color: '#b91c1c' }}>No tienes acceso a este tablero.</div>

  const esPrueba = tablero.plan === 'prueba'

  // Items del menú ⋯ de la barra
  const itemsBarra = [
    ...(esDueno ? [{ label: '👥 Miembros',         onClick: () => window.location.assign(`/tableros/${tableroId}/miembros`) }] : []),
    ...(esDueno && esPrueba ? [{ label: '⚡ Actualizar a Pro', onClick: () => window.location.assign(`/tableros/${tableroId}/pago`) }] : []),
    ...(esDueno && !esPrueba ? [{ label: '✓ Plan Pro activo',  onClick: () => {} }] : []),
  ]

  return (
    <div style={{ minHeight: '100dvh', background: 'var(--nb-azul)', display: 'flex', flexDirection: 'column', maxWidth: '100vw', overflowX: 'hidden' }}>

      {/* ── Barra del tablero ── */}
      <nav className="nb-nav-tablero">
        {/* Fila 1: volver · título · menú ⋯ */}
        <div className="nb-nav-fila1">
          <Link to="/tableros" className="nb-btn-barra volver" aria-label="Volver a tableros">←</Link>
          <span className="nb-nav-titulo">{tablero.titulo}</span>
          {/* Escritorio: botones inline */}
          <div style={{ display: 'none' }} className="nb-escritorio-botones">
            {esDueno && (
              <Link to={`/tableros/${tableroId}/miembros`} className="nb-btn-barra">Miembros</Link>
            )}
            {esDueno && esPrueba && (
              <Link to={`/tableros/${tableroId}/pago`}
                className="nb-btn-barra"
                style={{ background: 'var(--nb-pro)', borderColor: 'transparent' }}>
                Actualizar a Pro
              </Link>
            )}
          </div>
          {/* Menú ⋯ */}
          {itemsBarra.length > 0 && (
            <div style={{ position: 'relative' }}>
              <button className="nb-btn-barra" aria-label="Más opciones del tablero"
                onClick={() => setMenuBarra(v => !v)}>
                ⋯
              </button>
              {menuBarra && (
                <MenuFlotante items={itemsBarra} onCerrar={() => setMenuBarra(false)} />
              )}
            </div>
          )}
        </div>
        {/* Fila 2: + Columna · IA */}
        {esDueno && (
          <div className="nb-nav-fila2" style={{ width: '100%' }}>
            <button className="nb-btn-barra col"
              onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}>
              + Columna
            </button>
            <button className="nb-btn-barra ia"
              onClick={abrirIADesdeBarraSiHayColumnas}>
              ✨ Crear tarea con IA
            </button>
          </div>
        )}
      </nav>

      {/* Estilo escritorio para los botones inline */}
      <style>{`
        @media (min-width: 600px) {
          .nb-nav-tablero { flex-direction: row !important; flex-wrap: wrap; height: auto; min-height: 52px; }
          .nb-nav-fila1 { flex: 1; min-width: 0; }
          .nb-nav-fila2 { width: auto !important; flex-shrink: 0; }
          .nb-btn-barra.ia, .nb-btn-barra.col { flex: none; }
          .nb-escritorio-botones { display: flex !important; gap: 0.5rem; }
        }
      `}</style>

      {/* Alertas inline */}
      {errorPagina && (
        <div role="alert" style={{ background: '#fef2f2', color: '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem', display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          <span style={{ flex: 1 }}>{errorPagina}</span>
          <button onClick={() => setErrorPagina('')} style={{ background: 'none', border: 'none', cursor: 'pointer', color: '#b91c1c', fontSize: '1rem' }}>✕</button>
        </div>
      )}
      {avisoWS && (
        <div role="status" style={{ background: avisoWS === 'pago_aprobado' ? '#f0fdf4' : '#fef2f2', color: avisoWS === 'pago_aprobado' ? '#15803d' : '#b91c1c', padding: '0.6rem 1rem', fontSize: '0.875rem', display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
          <span style={{ flex: 1 }}>
            {avisoWS === 'pago_aprobado' ? '✅ ¡Pago aprobado! El tablero ahora es Pro.' : '❌ El pago fue rechazado.'}
          </span>
          <button onClick={() => setAvisoWS('')} style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '1rem' }}>✕</button>
        </div>
      )}

      {/* ── Kanban ── */}
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <div className="nb-kanban">
          {cargandoTareas && (
            <div style={{ color: 'rgba(255,255,255,0.7)', alignSelf: 'flex-start' }}>Cargando tareas…</div>
          )}

          {/* Estado vacío: sin columnas */}
          {!cargandoTareas && columnas.length === 0 && (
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
                {/* Encabezado columna */}
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem', marginBottom: '0.25rem' }}>
                  <span style={{ fontWeight: 600, fontSize: '0.9rem', flex: 1, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {col.nombre}
                  </span>
                  {esDueno && (
                    <div style={{ display: 'flex', gap: '0.1rem', flexShrink: 0 }}>
                      <button className="nb-btn-col-accion" title="Renombrar columna"
                        onClick={() => { setInputNombre(col.nombre); setErrorModal(''); setModalColumna({ tipo: 'editar', id: col.id, nombre: col.nombre }) }}>
                        ✏️
                      </button>
                      <button className="nb-btn-col-accion peligro" title="Eliminar columna"
                        onClick={() => { setErrorModal(''); setModalColumna({ tipo: 'eliminar', id: col.id }) }}>
                        🗑
                      </button>
                    </div>
                  )}
                </div>

                {/* Tareas */}
                <SortableContext items={tareasCol.map(t => `tarea-${t.id}`)} strategy={verticalListSortingStrategy}>
                  {tareasCol.map(t => (
                    <TarjetaTarea
                      key={t.id}
                      tarea={t}
                      esDueno={esDueno ?? false}
                      columnas={columnas}
                      onEdit={(t) => { setInputTitulo(t.titulo); setInputContenido(t.contenido ?? ''); setErrorModal(''); setMostrarAsistente(false); setModalTarea({ tipo: 'editar', tarea: t }) }}
                      onDelete={(t) => eliminarT.mutate(t.id)}
                      onEstado={(t, e) => { const cId = columnaParaEstado(e); if (cId) cambiarEstado.mutate({ id: t.id, estado: e, columnaId: cId }) }}
                      onMover={(tareaId, columnaId) => moverMut.mutate({ tareaId, columnaId })}
                      onComentarios={(t) => setTareaComentarios(t.id)}
                    />
                  ))}
                </SortableContext>

                {/* Añadir tarea */}
                <button className="nb-btn-add-tarea" onClick={() => abrirCrearTarea(col.id)}>
                  + Añadir tarea
                </button>
              </ColumnaDroppable>
            )
          })}

          {/* Tarjeta «+ Añadir columna» al final del scroll (solo propietario) */}
          {esDueno && columnas.length > 0 && (
            <div style={{ flexShrink: 0, width: '200px', display: 'flex', alignItems: 'flex-start', paddingTop: '0.25rem' }}>
              <button
                onClick={() => { setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}
                style={{ background: 'rgba(255,255,255,0.1)', border: '2px dashed rgba(255,255,255,0.3)', borderRadius: '12px', color: 'rgba(255,255,255,0.8)', cursor: 'pointer', padding: '0.75rem 1rem', fontSize: '0.9rem', fontWeight: 600, width: '100%', minHeight: '72px', display: 'flex', alignItems: 'center', justifyContent: 'center', gap: '0.4rem' }}>
                + Añadir columna
              </button>
            </div>
          )}
        </div>
      </DndContext>

      {/* ── Modal asistente IA (desde barra o desde "sin columnas") ── */}
      {mostrarAsistente && !modalTarea && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setMostrarAsistente(false) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem', fontSize: '1.1rem' }}>✨ Crear tarea con IA</h2>
            {columnas.length === 0 ? (
              <>
                <p style={{ color: '#64748b', fontSize: '0.875rem', marginBottom: '1rem' }}>
                  Primero necesitas al menos una columna en el tablero.
                </p>
                {esDueno && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
                    <button className="nb-btn-primario" style={{ width: '100%' }}
                      onClick={() => { setMostrarAsistente(false); crearColumnasBasicas() }}>
                      + Crear columnas básicas
                    </button>
                    <button className="nb-btn-secundario" style={{ width: '100%' }}
                      onClick={() => { setMostrarAsistente(false); setInputNombre(''); setErrorModal(''); setModalColumna('crear') }}>
                      + Crear una columna
                    </button>
                  </div>
                )}
                <button className="nb-btn-secundario" style={{ marginTop: '0.75rem', width: '100%' }}
                  onClick={() => setMostrarAsistente(false)}>
                  Cerrar
                </button>
              </>
            ) : (
              <AsistentePanel
                onSugerencia={(s: SugerenciaIA) => {
                  const colId = s.columna_id && columnas.some(c => c.id === s.columna_id)
                    ? s.columna_id : columnas[0].id
                  setInputTitulo(s.titulo)
                  setInputContenido(s.contenido)
                  if (s.prioridad) setInputPrioridad(s.prioridad)
                  if (s.fecha_limite) setInputFechaLimite(s.fecha_limite)
                  setMostrarAsistente(false)
                  setErrorModal('')
                  setModalTarea({ tipo: 'crear', columnaId: colId })
                }}
                onCerrar={() => setMostrarAsistente(false)}
              />
            )}
          </div>
        </div>
      )}

      {/* ── Modal tarea (crear / editar) ── */}
      {modalTarea && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModalTarea(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem', fontSize: '1.1rem' }}>
              {modalTarea.tipo === 'crear' ? 'Nueva tarea' : 'Editar tarea'}
            </h2>

            {/* IA dentro del modal */}
            {modalTarea.tipo === 'crear' && !mostrarAsistente && (
              <button className="nb-btn-primario" style={{ width: '100%', background: 'linear-gradient(135deg,var(--nb-ia),var(--nb-acento))', marginBottom: '0.75rem' }}
                onClick={() => setMostrarAsistente(true)}>
                ✨ Usar IA para redactar
              </button>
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

            {errorModal && (
              <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorModal}</p>
            )}

            <form onSubmit={e => {
              e.preventDefault()
              const titulo = inputTitulo.trim()
              if (!titulo) { setErrorModal('El título es obligatorio.'); return }
              if (modalTarea.tipo === 'crear') crearT.mutate({ titulo, columnaId: modalTarea.columnaId })
              else editarT.mutate({ id: modalTarea.tarea.id, datos: { titulo, contenido: inputContenido } })
            }} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>

              <div>
                <label className="nb-label">Título *</label>
                <input className="nb-input" value={inputTitulo} onChange={e => setInputTitulo(e.target.value)} maxLength={150} required />
              </div>
              <div>
                <label className="nb-label">Contenido</label>
                <textarea className="nb-input" value={inputContenido} onChange={e => setInputContenido(e.target.value)}
                  maxLength={5000} rows={3} style={{ resize: 'vertical' }} />
              </div>

              {modalTarea.tipo === 'crear' && (
                <>
                  <div>
                    <label className="nb-label">Prioridad</label>
                    <select className="nb-input" value={inputPrioridad} onChange={e => setInputPrioridad(e.target.value as PrioridadTarea)}>
                      <option value="baja">🟢 Baja</option>
                      <option value="media">🟡 Media</option>
                      <option value="alta">🔴 Alta</option>
                    </select>
                  </div>
                  <div>
                    <label className="nb-label">Fecha límite</label>
                    <input type="date" className="nb-input" value={inputFechaLimite} onChange={e => setInputFechaLimite(e.target.value)} />
                    {inputFechaLimite && (
                      <p style={{ fontSize: '0.75rem', color: '#64748b', marginTop: '0.25rem' }}>
                        Sugerida por la IA — puedes cambiarla o borrarla.
                      </p>
                    )}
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
            <input className="nb-input" value={inputNombre} onChange={e => setInputNombre(e.target.value)}
              placeholder="Nombre de la columna" maxLength={100} style={{ marginBottom: '1rem' }} />
            <div className="nb-acciones-modal">
              <button className="nb-btn-secundario" onClick={() => setModalColumna(null)}>Cancelar</button>
              <button className="nb-btn-primario"
                disabled={crearCol.isPending || editarCol.isPending}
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
            <p style={{ color: '#475569', marginBottom: '1rem' }}>
              Se eliminarán también las tareas que están en esta columna. Esta acción no se puede deshacer.
            </p>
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

      {/* ── Panel de comentarios ── */}
      {tareaComentarios !== null && (
        <ComentariosPanel tareaId={tareaComentarios} onCerrar={() => setTareaComentarios(null)} />
      )}
    </div>
  )
}
