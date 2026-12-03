import { Link } from 'react-router-dom'
import { obtenerRef } from '@/store/llegada'

export default function BienvenidaPage() {
  const ref = obtenerRef()

  return (
    <main style={{ minHeight: '100vh', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', padding: '2rem', background: 'linear-gradient(135deg, #2563eb 0%, #1e3a8a 100%)' }}>
      <div style={{ background: 'white', borderRadius: '16px', padding: '3rem', maxWidth: '480px', width: '100%', textAlign: 'center', boxShadow: '0 20px 60px rgba(0,0,0,0.2)' }}>
        <h1 style={{ fontSize: '2.5rem', fontWeight: 800, color: '#1e293b', marginBottom: '0.5rem' }}>
          Notix
        </h1>
        <p style={{ color: '#64748b', marginBottom: '2rem', fontSize: '1.1rem' }}>
          Gestiona tus proyectos con tableros Kanban. Colabora con tu equipo en tiempo real.
        </p>

        {/* data-cupon: visible cuando hay ?ref= (criterio de embudo).
            Siempre muestra BIENVENIDA10; el valor de ref no se expone. */}
        {ref && (
          <div
            data-cupon="BIENVENIDA10"
            style={{ background: '#eff6ff', border: '1px solid #bfdbfe', borderRadius: '8px', padding: '0.75rem 1rem', marginBottom: '1.5rem', color: '#1e40af', fontSize: '0.9rem' }}
          >
            🎁 Llegaste con un enlace especial. ¡Usa el código <strong>BIENVENIDA10</strong> al pagar para obtener tu descuento!
          </div>
        )}

        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
          <Link
            to="/registro"
            style={{ background: '#2563eb', color: 'white', padding: '0.875rem', borderRadius: '8px', fontWeight: 600, fontSize: '1rem', display: 'block' }}
          >
            Crear cuenta
          </Link>
          <Link
            to="/login"
            style={{ background: 'white', color: '#2563eb', padding: '0.875rem', borderRadius: '8px', fontWeight: 600, fontSize: '1rem', border: '2px solid #2563eb', display: 'block' }}
          >
            Iniciar sesión
          </Link>
        </div>

        <p style={{ marginTop: '2rem', fontSize: '0.75rem', color: '#94a3b8' }}>
          Al registrarte aceptas nuestro{' '}
          <Link to="/privacidad" style={{ color: '#2563eb' }}>aviso de privacidad</Link>.
        </p>
      </div>
    </main>
  )
}
