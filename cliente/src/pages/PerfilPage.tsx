import { Link, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getUsuario } from '@/api/auth'
import { obtenerUsuario, borrarSesion, obtenerToken } from '@/store/auth'

export default function PerfilPage() {
  const sesion = obtenerUsuario()
  const navegar = useNavigate()
  const token = obtenerToken()
  const { data: usuario, isLoading, isError } = useQuery({
    queryKey: ['usuario', sesion?.id],
    queryFn: () => getUsuario(sesion!.id),
    enabled: !!sesion?.id,
  })

  const apiUrl = (import.meta.env.VITE_API_URL as string) ?? ''
  const urlMCP = token ? `${apiUrl}/mcp?token=${token}` : ''

  function cerrarSesion() { borrarSesion(); navegar('/login') }

  async function copiarURL() {
    if (!urlMCP) return
    try {
      await navigator.clipboard.writeText(urlMCP)
    } catch {
      // fallback: seleccionar el texto
      const el = document.getElementById('mcp-url') as HTMLInputElement | null
      el?.select()
    }
  }

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '56px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to="/tableros" style={{ color: 'white', fontSize: '0.875rem' }}>← Tableros</Link>
        <span style={{ fontWeight: 700, marginLeft: 'auto' }}>Notix</span>
      </nav>
      <main style={{ maxWidth: '480px', margin: '2rem auto', padding: '0 1rem' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem' }}>Mi perfil</h1>
        {isLoading && <p style={{ color: '#64748b' }}>Cargando perfil…</p>}
        {isError && <p role="alert" style={{ color: '#b91c1c' }}>No pudimos cargar tu perfil. Inténtalo de nuevo.</p>}
        {!isLoading && !isError && usuario && (
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)', marginBottom: '1.5rem' }}>
            <dl style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '0.75rem', fontSize: '0.9rem' }}>
              <dt style={{ color: '#64748b', fontWeight: 500 }}>Nombre</dt>
              <dd>{usuario.nombre}</dd>
              {usuario.correo && (
                <>
                  <dt style={{ color: '#64748b', fontWeight: 500 }}>Correo</dt>
                  <dd>{usuario.correo}</dd>
                </>
              )}
              <dt style={{ color: '#64748b', fontWeight: 500 }}>Rol</dt>
              <dd style={{ textTransform: 'capitalize' }}>{sesion?.rol}</dd>
            </dl>
            <button onClick={cerrarSesion} style={{ marginTop: '1.5rem', background: '#dc2626', color: 'white', border: 'none', borderRadius: '8px', padding: '0.625rem 1.25rem', fontWeight: 600, cursor: 'pointer' }}>
              Cerrar sesión
            </button>
          </div>
        )}

        {/* Sección MCP */}
        {token && (
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
            <h2 style={{ fontSize: '1rem', fontWeight: 700, marginBottom: '0.5rem' }}>Conectar asistente IA (MCP)</h2>
            <p style={{ fontSize: '0.85rem', color: '#64748b', marginBottom: '1rem' }}>
              Usa esta dirección en tu cliente MCP para conectar el asistente con tu cuenta.
            </p>
            <div className="nb-mcp-row" style={{ marginBottom: '0.75rem' }}>
              <input
                id="mcp-url"
                readOnly
                value={urlMCP}
                className="nb-input"
                style={{ fontFamily: 'monospace', fontSize: '0.78rem', background: '#f8fafc', color: '#1e293b' }}
              />
              <button
                onClick={copiarURL}
                className="nb-btn-primario"
                style={{ whiteSpace: 'nowrap', flexShrink: 0 }}
              >
                Copiar
              </button>
            </div>
            <p style={{ fontSize: '0.78rem', color: '#d97706', margin: 0 }}>
              ⚠️ Este enlace incluye tu sesión. Vence en 8 horas — cópialo de nuevo cuando caduque.
            </p>
          </div>
        )}
      </main>
    </div>
  )
}
