import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { listarComentarios, crearComentario } from '@/api/comentarios'
import { ApiError } from '@/api/client'
import type { Comentario } from '@/types/api'

interface Props {
  tareaId: number
  onCerrar: () => void
}

function FechaRelativa({ fecha }: { fecha: string }) {
  const d = new Date(fecha)
  return <span style={{ fontSize: '0.75rem', color: '#94a3b8' }}>{d.toLocaleDateString('es')} {d.toLocaleTimeString('es', { hour: '2-digit', minute: '2-digit' })}</span>
}

export default function ComentariosPanel({ tareaId, onCerrar }: Props) {
  const qc = useQueryClient()
  const [texto, setTexto] = useState('')
  const [error, setError] = useState('')

  const { data: comentarios, isLoading, isError, refetch } = useQuery({
    queryKey: ['comentarios', tareaId],
    queryFn: () => listarComentarios(tareaId),
  })

  const crear = useMutation({
    mutationFn: () => crearComentario(tareaId, { texto: texto.trim() }),
    onSuccess: (c: Comentario) => {
      qc.setQueryData<Comentario[]>(['comentarios', tareaId], prev => [...(prev ?? []), c])
      setTexto('')
      setError('')
    },
    onError: (err) => setError(err instanceof ApiError ? err.message : 'Error al crear el comentario.'),
  })

  return (
    <div style={{ position: 'fixed', right: 0, top: 0, bottom: 0, width: 'min(320px, 100vw)', background: 'white', boxShadow: '-4px 0 16px rgba(0,0,0,0.12)', display: 'flex', flexDirection: 'column', zIndex: 60 }}>
      <div style={{ padding: '1rem', borderBottom: '1px solid #f1f5f9', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <h2 style={{ fontWeight: 600, fontSize: '1rem' }}>Comentarios</h2>
        <button onClick={onCerrar} style={{ background: 'none', border: 'none', fontSize: '1.25rem', cursor: 'pointer', color: '#64748b' }}>✕</button>
      </div>

      <div style={{ flex: 1, overflowY: 'auto', padding: '0.75rem', display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
        {isLoading && <p style={{ color: '#64748b', fontSize: '0.875rem' }}>Cargando comentarios…</p>}
        {isError && (
          <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem' }}>
            No pudimos cargar los comentarios. <button onClick={() => { void refetch() }}>Reintentar</button>
          </p>
        )}
        {!isLoading && !isError && (!comentarios || comentarios.length === 0) && (
          <p style={{ color: '#94a3b8', fontSize: '0.875rem', textAlign: 'center', marginTop: '2rem' }}>Sin comentarios aún.</p>
        )}
        {comentarios?.map(c => (
          <div key={c.id} style={{ background: '#f8fafc', borderRadius: '8px', padding: '0.625rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.25rem' }}>
              <span style={{ fontSize: '0.8rem', fontWeight: 500 }}>{c.autor_nombre || `Usuario ${c.autor_id}`}</span>
              <FechaRelativa fecha={c.creado} />
            </div>
            <p style={{ fontSize: '0.875rem', color: '#334155', whiteSpace: 'pre-wrap' }}>{c.texto}</p>
          </div>
        ))}
      </div>

      <div style={{ padding: '0.75rem', borderTop: '1px solid #f1f5f9' }}>
        {error && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.75rem', marginBottom: '0.5rem' }}>{error}</p>}
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          <textarea value={texto} onChange={e => setTexto(e.target.value)} placeholder="Escribe un comentario…" maxLength={2000} rows={2}
            style={{ flex: 1, border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem', resize: 'none', fontSize: '0.875rem' }}
            onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey && texto.trim()) { e.preventDefault(); crear.mutate() } }} />
          <button onClick={() => crear.mutate()} disabled={crear.isPending || !texto.trim()}
            style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem 0.75rem', cursor: 'pointer', alignSelf: 'flex-end', opacity: !texto.trim() ? 0.5 : 1 }}>
            ↑
          </button>
        </div>
      </div>
    </div>
  )
}
