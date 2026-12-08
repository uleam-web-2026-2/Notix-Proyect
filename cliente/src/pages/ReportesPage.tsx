import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getTareasPorColumna, getTareasPorPrioridad, getPagosPorMetodo } from '@/api/graphql'
import { ApiError } from '@/api/client'

function mensajeErrorReporte(error: unknown) {
  if (error instanceof ApiError && error.status === 403) return 'Solo el propietario puede ver reportes.'
  return 'No pudimos cargar los reportes. Inténtalo de nuevo.'
}

export default function ReportesPage() {
  const columnas = useQuery({ queryKey: ['gql-columnas'], queryFn: getTareasPorColumna })
  const prioridades = useQuery({ queryKey: ['gql-prioridades'], queryFn: getTareasPorPrioridad })
  const pagos = useQuery({ queryKey: ['gql-pagos-por-metodo'], queryFn: getPagosPorMetodo })

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '56px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to="/tableros" style={{ color: 'white', fontSize: '0.875rem' }}>← Tableros</Link>
        <span style={{ fontWeight: 700 }}>Reportes</span>
      </nav>
      <main style={{ maxWidth: '960px', margin: '0 auto', padding: '2rem 1rem' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem' }}>Reportes de tableros</h1>

        {/* Reporte 1: tareas por columna */}
        <section style={{ marginBottom: '2rem' }}>
          <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '1rem' }}>Tareas por columna</h2>
          {columnas.isLoading && <p style={{ color: '#64748b' }}>Cargando reportes…</p>}
          {columnas.isError && <p role="alert" style={{ color: '#b91c1c' }}>{mensajeErrorReporte(columnas.error)}</p>}
          {!columnas.isLoading && !columnas.isError && columnas.data?.tareasPorColumna?.length === 0 && (
            <p style={{ color: '#64748b' }}>Aún no tienes tareas en tus tableros.</p>
          )}
          {columnas.data?.tareasPorColumna?.map(t => (
            <div key={t.id} style={{ background: 'white', borderRadius: '10px', padding: '1rem', marginBottom: '0.75rem', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
              <p style={{ fontWeight: 600, marginBottom: '0.5rem' }}>{t.titulo}</p>
              {t.columnas.map(c => (
                <div key={c.id} style={{ marginLeft: '0.5rem', marginBottom: '0.25rem' }}>
                  <span style={{ fontSize: '0.875rem', color: '#475569' }}>{c.nombre}: </span>
                  <span style={{ fontSize: '0.875rem', fontWeight: 500 }}>{c.tareas.length} tarea{c.tareas.length !== 1 ? 's' : ''}</span>
                </div>
              ))}
            </div>
          ))}
        </section>

        {/* Reporte 2: tareas por prioridad */}
        <section>
          <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '1rem' }}>Tareas por prioridad</h2>
          {prioridades.isLoading && <p style={{ color: '#64748b' }}>Cargando reportes…</p>}
          {prioridades.isError && <p role="alert" style={{ color: '#b91c1c' }}>{mensajeErrorReporte(prioridades.error)}</p>}
          {!prioridades.isLoading && !prioridades.isError && prioridades.data?.tareasPorPrioridad?.length === 0 && (
            <p style={{ color: '#64748b' }}>Aún no tienes tareas en tus tableros.</p>
          )}
          {prioridades.data?.tareasPorPrioridad?.map(t => (
            <div key={t.id} style={{ background: 'white', borderRadius: '10px', padding: '1rem', marginBottom: '0.75rem', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
              <p style={{ fontWeight: 600, marginBottom: '0.5rem' }}>{t.titulo}</p>
              {t.prioridades.map(p => (
                <div key={p.prioridad} style={{ marginLeft: '0.5rem', marginBottom: '0.25rem', display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
                  <span style={{ fontSize: '0.875rem', color: '#475569', textTransform: 'capitalize' }}>{p.prioridad}:</span>
                  <span style={{ fontSize: '0.875rem', fontWeight: 500 }}>{p.total}</span>
                </div>
              ))}
            </div>
          ))}
        </section>

        {/* Reporte 3: solicitudes y monto cobrado por método de pago */}
        <section>
          <h2 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '1rem' }}>Pagos por método</h2>
          {pagos.isLoading && <p style={{ color: '#64748b' }}>Cargando pagos…</p>}
          {pagos.isError && <p role="alert" style={{ color: '#b91c1c' }}>{mensajeErrorReporte(pagos.error)}</p>}
          {!pagos.isLoading && !pagos.isError && pagos.data?.pagosPorMetodo?.length === 0 && (
            <p style={{ color: '#64748b' }}>Aún no hay solicitudes de pago.</p>
          )}
          {pagos.data?.pagosPorMetodo && pagos.data.pagosPorMetodo.length > 0 && (
            <div style={{ overflowX: 'auto', background: 'white', borderRadius: '10px', padding: '1rem', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
              <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left' }}>
                <thead><tr>
                  <th style={{ padding: '0.6rem', borderBottom: '1px solid #e2e8f0' }}>Método</th>
                  <th style={{ padding: '0.6rem', borderBottom: '1px solid #e2e8f0' }}>Solicitudes</th>
                  <th style={{ padding: '0.6rem', borderBottom: '1px solid #e2e8f0' }}>Monto cobrado (centavos)</th>
                </tr></thead>
                <tbody>{pagos.data.pagosPorMetodo.map(p => (
                  <tr key={p.metodo}>
                    <td style={{ padding: '0.6rem', borderBottom: '1px solid #f1f5f9', textTransform: 'capitalize' }}>{p.metodo === 'deuna' ? 'DeUna' : p.metodo}</td>
                    <td style={{ padding: '0.6rem', borderBottom: '1px solid #f1f5f9' }}>{p.cantidad}</td>
                    <td style={{ padding: '0.6rem', borderBottom: '1px solid #f1f5f9' }}>{p.montoCobrado}</td>
                  </tr>
                ))}</tbody>
              </table>
            </div>
          )}
        </section>
      </main>
    </div>
  )
}
