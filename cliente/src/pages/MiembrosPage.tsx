import { useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { listarCompartidos, invitar, revocarCompartido } from '@/api/tableros'
import { ApiError } from '@/api/client'

export default function MiembrosPage() {
  const { id } = useParams<{ id: string }>()
  const tableroId = Number(id)
  const qc = useQueryClient()
  const [correo, setCorreo] = useState('')
  const [errorInvitar, setErrorInvitar] = useState('')
  const [exitoInvitar, setExitoInvitar] = useState('')

  const { data: miembros, isLoading, isError, error: errorCargaMiembros } = useQuery({
    queryKey: ['compartidos', tableroId],
    queryFn: () => listarCompartidos(tableroId),
  })

  const invitarMutacion = useMutation({
    mutationFn: () => invitar(tableroId, { correo: correo.trim() }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['compartidos', tableroId] })
      setExitoInvitar(`Se invitó a ${correo.trim()} correctamente.`)
      setCorreo('')
      setErrorInvitar('')
    },
    onError: (err) => {
      setExitoInvitar('')
      if (err instanceof ApiError) {
        if (err.status === 409) setErrorInvitar('Esa persona ya comparte este tablero.')
        else if (err.status === 422) setErrorInvitar('La persona debe registrarse en Notix antes de poder ser invitada.')
        else setErrorInvitar(err.message)
      } else setErrorInvitar('No se pudo enviar la invitación.')
    },
  })

  const revocar = useMutation({
    mutationFn: (compartidoId: number) => revocarCompartido(compartidoId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['compartidos', tableroId] }),
    onError: () => setErrorInvitar('No se pudo revocar el acceso.'),
  })

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '52px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to={`/tableros/${tableroId}`} style={{ color: 'white', fontSize: '0.875rem' }}>← Volver</Link>
        <span style={{ fontWeight: 600 }}>Miembros del tablero</span>
      </nav>
      <main style={{ maxWidth: '540px', margin: '2rem auto', padding: '0 1rem' }}>
        {/* Invitar */}
        <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', marginBottom: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
          <h2 style={{ fontWeight: 600, marginBottom: '0.75rem', fontSize: '1rem' }}>Invitar colaborador</h2>
          {exitoInvitar && <p role="status" style={{ color: '#15803d', fontSize: '0.875rem', marginBottom: '0.5rem' }}>{exitoInvitar}</p>}
          {errorInvitar && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.5rem' }}>{errorInvitar}</p>}
          <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
            <input type="email" value={correo} onChange={e => setCorreo(e.target.value)} placeholder="correo@ejemplo.com"
              style={{ flex: '1 1 180px', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', minWidth: 0 }} />
            <button onClick={() => invitarMutacion.mutate()} disabled={invitarMutacion.isPending || !correo.trim()}
              style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 1rem', fontWeight: 600, whiteSpace: 'nowrap', cursor: 'pointer', minHeight: '44px', opacity: invitarMutacion.isPending || !correo.trim() ? 0.6 : 1 }}>
              {invitarMutacion.isPending ? 'Enviando…' : 'Invitar'}
            </button>
          </div>
        </div>

        {/* Lista de miembros */}
        <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
          <h2 style={{ fontWeight: 600, marginBottom: '0.75rem', fontSize: '1rem' }}>Colaboradores activos</h2>
          {isLoading && <p style={{ color: '#64748b' }}>Cargando miembros…</p>}
          {isError && (
            <p role="alert" style={{ color: '#b91c1c' }}>
              {errorCargaMiembros instanceof ApiError && [401, 403].includes(errorCargaMiembros.status)
                ? 'No puedes ver los miembros de este tablero.'
                : 'No pudimos cargar los miembros. Inténtalo de nuevo.'}
            </p>
          )}
          {!isLoading && !isError && (!miembros || miembros.length === 0) && (
            <p style={{ color: '#64748b', fontSize: '0.875rem' }}>Aún no hay colaboradores.</p>
          )}
          <ul style={{ listStyle: 'none', display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
            {miembros?.map(m => (
              <li key={m.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.625rem', background: '#f8fafc', borderRadius: '8px' }}>
                <span style={{ fontSize: '0.9rem' }}>{m.usuario_nombre || `Usuario ${m.usuario_id}`}</span>
                <button onClick={() => revocar.mutate(m.id)} disabled={revocar.isPending}
                  style={{ background: 'none', border: '1px solid #fca5a5', color: '#dc2626', borderRadius: '6px', padding: '0.25rem 0.625rem', fontSize: '0.75rem', cursor: 'pointer' }}>
                  Revocar
                </button>
              </li>
            ))}
          </ul>
        </div>
      </main>
    </div>
  )
}
