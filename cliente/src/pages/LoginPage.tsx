import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { login } from '@/api/auth'
import { guardarSesion } from '@/store/auth'
import { ApiError } from '@/api/client'

export default function LoginPage() {
  const [correo, setCorreo] = useState('')
  const [clave, setClave] = useState('')
  const [cargando, setCargando] = useState(false)
  const [error, setError] = useState('')
  const navegar = useNavigate()

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!correo.trim() || !clave) {
      setError('El correo y la clave son obligatorios.')
      return
    }
    setCargando(true)
    setError('')
    try {
      const resp = await login({ correo: correo.trim(), clave })
      guardarSesion(resp.token, resp.usuario)
      navegar('/tableros')
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 429) setError('Demasiados intentos seguidos. Espera un momento e inténtalo de nuevo.')
        else if (err.status === 401) setError('Correo o clave incorrectos.')
        else setError('No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.')
      } else {
        setError('No pudimos conectar con el servidor. Inténtalo de nuevo en unos minutos.')
      }
    } finally {
      setCargando(false)
    }
  }

  return (
    <main style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '1rem', background: '#f0f4f8' }}>
      <div style={{ background: 'white', borderRadius: '12px', padding: '2rem', width: '100%', maxWidth: '400px', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem', textAlign: 'center' }}>Iniciar sesión</h1>

        {error && (
          <div role="alert" style={{ background: '#fef2f2', border: '1px solid #fca5a5', color: '#b91c1c', padding: '0.75rem', borderRadius: '8px', marginBottom: '1rem', fontSize: '0.875rem' }}>
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
          <div>
            <label htmlFor="correo" style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Correo</label>
            <input id="correo" type="email" autoComplete="email" value={correo} onChange={e => setCorreo(e.target.value)} required
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.625rem 0.75rem' }} />
          </div>
          <div>
            <label htmlFor="clave" style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Contraseña</label>
            <input id="clave" type="password" autoComplete="current-password" value={clave} onChange={e => setClave(e.target.value)} required
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.625rem 0.75rem' }} />
          </div>
          <button type="submit" disabled={cargando}
            style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '8px', padding: '0.75rem', fontWeight: 600, opacity: cargando ? 0.6 : 1 }}>
            {cargando ? 'Iniciando sesión…' : 'Iniciar sesión'}
          </button>
          {cargando && (
            <p style={{ fontSize: '0.78rem', color: '#64748b', textAlign: 'center', margin: 0 }}>
              Estamos conectando con el servidor, puede tardar un momento.
            </p>
          )}
        </form>

        <p style={{ marginTop: '1.5rem', textAlign: 'center', fontSize: '0.875rem', color: '#64748b' }}>
          ¿Sin cuenta? <Link to="/registro">Regístrate</Link>
        </p>
      </div>
    </main>
  )
}
