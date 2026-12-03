import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { registro } from '@/api/auth'
import { obtenerLlegada } from '@/store/llegada'
import { ApiError } from '@/api/client'

export default function RegistroPage() {
  const [nombre, setNombre] = useState('')
  const [correo, setCorreo] = useState('')
  const [clave, setClave] = useState('')
  const [aceptaContacto, setAceptaContacto] = useState(false)
  const [cargando, setCargando] = useState(false)
  const [error, setError] = useState('')
  const navegar = useNavigate()
  const llegada = obtenerLlegada()

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!nombre.trim() || !correo.trim() || !clave) {
      setError('El nombre, el correo y la contraseña son obligatorios.')
      return
    }
    if (clave.length < 8) {
      setError('La contraseña debe tener al menos 8 caracteres.')
      return
    }
    setCargando(true)
    setError('')
    try {
      // POST /registro no devuelve token; redirige a /login para que el
      // usuario inicie sesión (único emisor de token).
      await registro({
        nombre: nombre.trim(),
        correo: correo.trim(),
        clave,
        acepta_contacto: aceptaContacto,
        ...(llegada ? { ref: llegada.ref, llegada_en: llegada.llegada_en } : {}),
      })
      navegar('/login')
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) setError('Ese correo ya tiene una cuenta. Inicia sesión.')
        else if (err.status === 429) setError('Demasiadas solicitudes. Espera un momento.')
        else setError(err.message || 'Los datos no son válidos.')
      } else {
        setError('No se pudo conectar con el servidor.')
      }
    } finally {
      setCargando(false)
    }
  }

  return (
    <main style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '1rem', background: '#f0f4f8' }}>
      <div style={{ background: 'white', borderRadius: '12px', padding: '2rem', width: '100%', maxWidth: '440px', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '0.5rem', textAlign: 'center' }}>Crear cuenta</h1>
        <p style={{ textAlign: 'center', fontSize: '0.875rem', color: '#64748b', marginBottom: '1.5rem' }}>
          Al registrarte aceptas el{' '}
          <Link to="/privacidad" target="_blank">aviso de privacidad</Link>.
        </p>

        {error && (
          <div role="alert" style={{ background: '#fef2f2', border: '1px solid #fca5a5', color: '#b91c1c', padding: '0.75rem', borderRadius: '8px', marginBottom: '1rem', fontSize: '0.875rem' }}>
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
          <div>
            <label htmlFor="nombre" style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Nombre</label>
            <input id="nombre" type="text" autoComplete="name" value={nombre} onChange={e => setNombre(e.target.value)} required maxLength={150}
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.625rem 0.75rem' }} />
          </div>
          <div>
            <label htmlFor="correo-reg" style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Correo</label>
            <input id="correo-reg" type="email" autoComplete="email" value={correo} onChange={e => setCorreo(e.target.value)} required
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.625rem 0.75rem' }} />
          </div>
          <div>
            <label htmlFor="clave-reg" style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Contraseña</label>
            <input id="clave-reg" type="password" autoComplete="new-password" value={clave} onChange={e => setClave(e.target.value)} required minLength={8}
              style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.625rem 0.75rem' }} />
            <p style={{ fontSize: '0.75rem', color: '#64748b', marginTop: '0.25rem' }}>Mínimo 8 caracteres.</p>
          </div>

          {/* Consentimiento de contacto (opcional) */}
          <label style={{ display: 'flex', alignItems: 'flex-start', gap: '0.5rem', cursor: 'pointer', fontSize: '0.875rem' }}>
            <input type="checkbox" checked={aceptaContacto} onChange={e => setAceptaContacto(e.target.checked)}
              style={{ marginTop: '2px', flexShrink: 0 }} />
            <span style={{ color: '#475569' }}>
              ¿Podemos escribirte para una pregunta corta sobre tu experiencia? (opcional)
            </span>
          </label>

          <button type="submit" disabled={cargando}
            style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '8px', padding: '0.75rem', fontWeight: 600, opacity: cargando ? 0.6 : 1 }}>
            {cargando ? 'Creando tu cuenta…' : 'Crear cuenta'}
          </button>
          {cargando && (
            <p style={{ fontSize: '0.78rem', color: '#64748b', textAlign: 'center', margin: 0 }}>
              Estamos conectando con el servidor, puede tardar un momento.
            </p>
          )}
        </form>

        <p style={{ marginTop: '1.5rem', textAlign: 'center', fontSize: '0.875rem', color: '#64748b' }}>
          ¿Ya tienes cuenta? <Link to="/login">Inicia sesión</Link>
        </p>
      </div>
    </main>
  )
}
