import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { listarTableros, crearTablero, actualizarTablero, eliminarTablero } from '@/api/tableros'
import { borrarSesion, obtenerUsuario } from '@/store/auth'
import { ApiError } from '@/api/client'
import type { Tablero } from '@/types/api'

type Modal = null | 'crear' | 'actualizar' | { tipo: 'editar'; tablero: Tablero } | { tipo: 'eliminar'; tablero: Tablero }

function planEtiqueta(plan: string) {
  if (plan === 'pro') return { texto: 'Pro', color: '#16a34a' }
  return { texto: 'Periodo gratuito', color: '#d97706' }
}

export default function TablerosPage() {
  const qc = useQueryClient()
  const navegar = useNavigate()
  const usuario = obtenerUsuario()
  const [modal, setModal] = useState<Modal>(null)
  const [titulo, setTitulo] = useState('')
  const [descripcion, setDescripcion] = useState('')
  const [errorForm, setErrorForm] = useState('')

  const { data: tableros, isLoading, isError, refetch } = useQuery({
    queryKey: ['tableros'],
    queryFn: listarTableros,
  })
  const tablerosActualizables = (tableros ?? []).filter(
    t => t.plan === 'prueba' && t.creador_id === usuario?.id,
  )

  const crear = useMutation({
    mutationFn: () => crearTablero({ titulo: titulo.trim(), descripcion: descripcion.trim() }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tableros'] }); setModal(null); setTitulo(''); setDescripcion('') },
    onError: (err) => setErrorForm(err instanceof ApiError ? err.message : 'No se pudo crear el tablero. Inténtalo de nuevo.'),
  })

  const editar = useMutation({
    mutationFn: ({ id, datos }: { id: number; datos: { titulo?: string; descripcion?: string } }) =>
      actualizarTablero(id, datos),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tableros'] }); setModal(null) },
    onError: (err) => setErrorForm(err instanceof ApiError ? err.message : 'No se pudo actualizar el tablero.'),
  })

  const eliminar = useMutation({
    mutationFn: (id: number) => eliminarTablero(id),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tableros'] }); setModal(null) },
    onError: (err) => {
      if (err instanceof ApiError && err.status === 409)
        setErrorForm('Este tablero tiene un pago en curso y no se puede eliminar.')
      else setErrorForm(err instanceof ApiError ? err.message : 'No se pudo eliminar el tablero.')
    },
  })

  function cerrarSesion() { borrarSesion(); navegar('/login') }

  function abrirEditar(t: Tablero) { setTitulo(t.titulo); setDescripcion(t.descripcion); setErrorForm(''); setModal({ tipo: 'editar', tablero: t }) }
  function abrirEliminar(t: Tablero) { setErrorForm(''); setModal({ tipo: 'eliminar', tablero: t }) }
  function abrirCrear() { setTitulo(''); setDescripcion(''); setErrorForm(''); setModal('crear') }

  function handleGuardar(e: React.FormEvent) {
    e.preventDefault()
    if (!titulo.trim()) { setErrorForm('El título es obligatorio.'); return }
    if (modal === 'crear') crear.mutate()
    else if (modal && typeof modal === 'object' && modal.tipo === 'editar')
      editar.mutate({ id: modal.tablero.id, datos: { titulo: titulo.trim(), descripcion: descripcion.trim() } })
  }

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      {/* Barra de navegación */}
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '56px', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <span style={{ fontWeight: 700, fontSize: '1.25rem' }}>Notix</span>
        <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
          {usuario?.rol === 'propietario' && (
            <Link to="/reportes" style={{ color: 'white', fontSize: '0.875rem' }}>Reportes</Link>
          )}
          <Link to="/perfil" style={{ color: 'white', fontSize: '0.875rem' }}>{usuario?.nombre}</Link>
          <button onClick={cerrarSesion} style={{ background: 'rgba(255,255,255,0.15)', color: 'white', border: 'none', borderRadius: '6px', padding: '0.375rem 0.75rem', cursor: 'pointer', fontSize: '0.875rem' }}>Salir</button>
        </div>
      </nav>

      <main style={{ maxWidth: '960px', margin: '0 auto', padding: '2rem 1rem' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem', flexWrap: 'wrap', gap: '0.75rem' }}>
          <h1 style={{ fontSize: '1.5rem', fontWeight: 700, margin: 0 }}>Mis tableros</h1>
          <div style={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: '0.5rem' }}>
            {tablerosActualizables.length > 0 && (
              <button onClick={() => setModal('actualizar')} style={{ background: '#d97706', color: 'white', border: 'none', borderRadius: '8px', padding: '0.625rem 1rem', fontWeight: 700, cursor: 'pointer', minHeight: '44px' }}>
                ⭐ Actualizar a Pro
              </button>
            )}
            <button onClick={abrirCrear} style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '8px', padding: '0.625rem 1.25rem', fontWeight: 600, cursor: 'pointer', minHeight: '44px' }}>
              + Nuevo tablero
            </button>
          </div>
        </div>

        {isLoading && <p style={{ color: '#64748b' }}>Cargando tableros…</p>}
        {isError && (
          <div role="alert" style={{ background: '#fef2f2', border: '1px solid #fca5a5', borderRadius: '8px', padding: '1rem', display: 'flex', flexDirection: 'column', gap: '0.75rem', maxWidth: '480px' }}>
            <p style={{ color: '#b91c1c', margin: 0 }}>No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.</p>
            <button onClick={() => refetch()} style={{ alignSelf: 'flex-start', background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 1rem', cursor: 'pointer', fontWeight: 600, fontSize: '0.875rem' }}>
              Reintentar
            </button>
          </div>
        )}
        {!isLoading && !isError && tableros?.length === 0 && (
          <p style={{ color: '#64748b' }}>Aún no tienes tableros. Crea el primero.</p>
        )}

        <div className="nb-grid-tableros">
          {tableros?.map(t => {
            const { texto: planTexto, color: planColor } = planEtiqueta(t.plan)
            return (
              <div key={t.id} style={{ background: 'white', borderRadius: '12px', padding: '1.25rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '0.5rem' }}>
                  <Link to={`/tableros/${t.id}`} style={{ fontWeight: 600, color: '#1e293b', flex: 1, marginRight: '0.5rem' }}>{t.titulo}</Link>
                  <span style={{ fontSize: '0.75rem', background: `${planColor}20`, color: planColor, padding: '0.2rem 0.5rem', borderRadius: '100px', whiteSpace: 'nowrap' }}>{planTexto}</span>
                </div>
                {t.descripcion && <p style={{ fontSize: '0.875rem', color: '#64748b', marginBottom: '1rem' }}>{t.descripcion}</p>}
                {t.plan === 'prueba' && t.prueba_hasta && (
                  <p style={{ fontSize: '0.75rem', color: '#d97706', marginBottom: '0.75rem' }}>
                    Periodo gratuito hasta {new Date(t.prueba_hasta).toLocaleDateString('es')}
                  </p>
                )}
                {t.creador_id === usuario?.id && (
                  <div style={{ display: 'flex', gap: '0.5rem', borderTop: '1px solid #f1f5f9', paddingTop: '0.75rem', marginTop: '0.25rem' }}>
                    <button onClick={() => abrirEditar(t)} style={{ fontSize: '0.8rem', background: 'none', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.25rem 0.625rem', color: '#475569', cursor: 'pointer' }}>Editar</button>
                    <button onClick={() => abrirEliminar(t)} style={{ fontSize: '0.8rem', background: 'none', border: '1px solid #fca5a5', borderRadius: '6px', padding: '0.25rem 0.625rem', color: '#dc2626', cursor: 'pointer' }}>Eliminar</button>
                  </div>
                )}
              </div>
            )
          })}
        </div>
      </main>

      {modal === 'actualizar' && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModal(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '0.5rem' }}>Actualizar a Pro</h2>
            <p style={{ color: '#64748b', marginTop: 0 }}>Elige el tablero al que quieres actualizar el plan.</p>
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
              {tablerosActualizables.map(t => (
                <Link
                  key={t.id}
                  to={`/tableros/${t.id}/pago`}
                  onClick={() => setModal(null)}
                  style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '0.75rem', border: '1px solid #cbd5e1', borderRadius: '8px', padding: '0.75rem 1rem', color: '#1e293b', textDecoration: 'none', minHeight: '48px' }}
                >
                  <span>{t.titulo}</span>
                  <span aria-hidden="true" style={{ color: '#d97706', fontWeight: 700 }}>Actualizar →</span>
                </Link>
              ))}
            </div>
            <div className="nb-acciones-modal">
              <button type="button" className="nb-btn-secundario" onClick={() => setModal(null)}>Cancelar</button>
            </div>
          </div>
        </div>
      )}

      {/* Modal crear / editar */}
      {(modal === 'crear' || (modal && typeof modal === 'object' && modal.tipo === 'editar')) && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModal(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '1rem' }}>{modal === 'crear' ? 'Nuevo tablero' : 'Editar tablero'}</h2>
            {errorForm && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorForm}</p>}
            <form onSubmit={handleGuardar} style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
              <div>
                <label className="nb-label">Título *</label>
                <input className="nb-input" value={titulo} onChange={e => setTitulo(e.target.value)} maxLength={150} required />
              </div>
              <div>
                <label className="nb-label">Descripción</label>
                <textarea className="nb-input" value={descripcion} onChange={e => setDescripcion(e.target.value)} maxLength={1000} rows={2} style={{ resize: 'vertical' }} />
              </div>
              <div className="nb-acciones-modal">
                <button type="button" className="nb-btn-secundario" onClick={() => setModal(null)}>Cancelar</button>
                <button type="submit" className="nb-btn-primario" disabled={crear.isPending || editar.isPending}>
                  {crear.isPending || editar.isPending ? 'Guardando…' : 'Guardar'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal eliminar */}
      {modal && typeof modal === 'object' && modal.tipo === 'eliminar' && (
        <div className="nb-sheet-backdrop" onClick={e => { if (e.target === e.currentTarget) setModal(null) }}>
          <div className="nb-sheet">
            <h2 style={{ fontWeight: 700, marginBottom: '0.75rem' }}>Eliminar tablero</h2>
            <p style={{ color: '#475569', marginBottom: '1rem' }}>¿Estás seguro? Se eliminarán el tablero, sus columnas y sus tareas.</p>
            {errorForm && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{errorForm}</p>}
            <div className="nb-acciones-modal">
              <button className="nb-btn-secundario" onClick={() => setModal(null)}>Cancelar</button>
              <button className="nb-btn-peligro" onClick={() => eliminar.mutate(modal.tablero.id)} disabled={eliminar.isPending}>
                {eliminar.isPending ? 'Eliminando…' : 'Sí, eliminar'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
