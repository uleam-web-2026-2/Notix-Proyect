import { useState } from 'react'
import { interpretarFrase } from '@/api/ia'
import { ApiError } from '@/api/client'
import type { SugerenciaIA } from '@/api/ia'

interface Props {
  onSugerencia: (s: SugerenciaIA) => void
  onCerrar: () => void
}

export default function AsistentePanel({ onSugerencia, onCerrar }: Props) {
  const [texto, setTexto] = useState('')
  const [cargando, setCargando] = useState(false)
  const [error, setError] = useState('')

  async function handleEnviar(e: React.FormEvent) {
    e.preventDefault()
    if (!texto.trim()) return
    setCargando(true)
    setError('')
    try {
      const sugerencia = await interpretarFrase(texto.trim())
      onSugerencia(sugerencia)
      setTexto('')
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 429) setError('Usaste el asistente demasiadas veces en la última hora. Puedes seguir llenando el formulario a mano.')
        else if (err.status === 503) setError('El asistente no está disponible en este momento. Puedes llenar el formulario a mano.')
        else setError('No se entendió la frase. Intenta con algo como: «el viernes entregar el informe».')
      } else setError('No se pudo conectar con el servidor.')
    } finally {
      setCargando(false)
    }
  }

  return (
    <div style={{ background: '#eff6ff', border: '1px solid #bfdbfe', borderRadius: '10px', padding: '1rem', marginBottom: '0.75rem' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '0.5rem' }}>
        <span style={{ fontSize: '0.875rem', fontWeight: 600, color: '#1e40af' }}>✨ Asistente de IA</span>
        <button onClick={onCerrar} style={{ background: 'none', border: 'none', color: '#64748b', cursor: 'pointer', fontSize: '0.875rem' }}>✕</button>
      </div>
      {/* Aviso de privacidad: el PDF exige que el usuario sepa que sus datos pasan por un proveedor de IA */}
      <p style={{ fontSize: '0.72rem', color: '#64748b', margin: '0 0 0.5rem', background: '#f0f9ff', borderRadius: '6px', padding: '0.4rem 0.5rem', border: '1px solid #bae6fd' }}>
        🔒 Se envía tu frase y el contexto con nombres de tableros y columnas a un proveedor externo (Gemini o Groq). No incluyas datos personales o confidenciales. Ver{' '}
        <a href="/privacidad" target="_blank" style={{ color: '#2563eb' }}>aviso de privacidad</a>.
      </p>
      <form onSubmit={handleEnviar} style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
        <input value={texto} onChange={e => setTexto(e.target.value.slice(0, 300))} placeholder="Describe la tarea en una frase…" disabled={cargando}
          style={{ border: '1px solid #93c5fd', borderRadius: '6px', padding: '0.5rem', fontSize: '0.875rem', background: 'white' }} />
        {error && <p role="alert" style={{ color: '#b91c1c', fontSize: '0.75rem' }}>{error}</p>}
        <button type="submit" disabled={cargando || !texto.trim()}
          style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '6px', padding: '0.5rem', fontSize: '0.875rem', cursor: 'pointer', opacity: !texto.trim() || cargando ? 0.6 : 1 }}>
          {cargando ? 'Interpretando tu frase…' : 'Crear sugerencia'}
        </button>
      </form>
    </div>
  )
}
