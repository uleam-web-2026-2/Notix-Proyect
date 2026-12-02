import { Link, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getUsuario } from '@/api/auth'
import { obtenerUsuario, borrarSesion } from '@/store/auth'

export default function PerfilPage() {
  const sesion = obtenerUsuario()
  const navegar = useNavigate()
  const { data: usuario, isLoading } = useQuery({
    queryKey: ['usuario', sesion?.id],
    queryFn: () => getUsuario(sesion!.id),
    enabled: !!sesion?.id,
  })

  function cerrarSesion() { borrarSesion(); navegar('/login') }

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '56px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to="/tableros" style={{ color: 'white', fontSize: '0.875rem' }}>← Tableros</Link>
        <span style={{ fontWeight: 700, marginLeft: 'auto' }}>Notix</span>
      </nav>
      <main style={{ maxWidth: '480px', margin: '2rem auto', padding: '0 1rem' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem' }}>Mi perfil</h1>
        {isLoading && <p style={{ color: '#64748b' }}>Cargando perfil…</p>}
        {!isLoading && usuario && (
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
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
      </main>
    </div>
  )
}
