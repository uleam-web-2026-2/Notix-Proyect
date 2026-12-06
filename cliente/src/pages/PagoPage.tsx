import { useState, useEffect, useRef } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { getTablero } from '@/api/tableros'
import { pagar, getPago } from '@/api/pagos'
import { ApiError } from '@/api/client'
import { useWebSocket } from '@/hooks/useWebSocket'
import { obtenerRef } from '@/store/llegada'
import type { AvisoWS } from '@/types/api'

// Tarjetas de demo (el formulario dice «Pago de prueba»).
const TARJETA_APROBADA = '4242 4242 4242 4242'
const TARJETA_RECHAZADA = '4000 0000 0000 0002'

export default function PagoPage() {
  const { id } = useParams<{ id: string }>()
  const tableroId = Number(id)
  const qc = useQueryClient()
  // Si hay ref guardado (llegó por el enlace), el cupón se prellena.
  // El ref no se muestra; solo actúa como señal.
  const [tarjeta, setTarjeta] = useState('')
  const [cupon, setCupon] = useState(obtenerRef() ? 'BIENVENIDA10' : '')
  const [mensaje, setMensaje] = useState('')
  const [aviso, setAviso] = useState<'pago_aprobado' | 'pago_rechazado' | ''>('')

  const { data: tablero, isLoading: cargandoTablero, isError: errorTablero } = useQuery({ queryKey: ['tablero', tableroId], queryFn: () => getTablero(tableroId) })
  const {
    data: pagoActual,
    isLoading: cargandoPago,
    isError: errorConsultaPago,
    error: detalleErrorPago,
    refetch: recargarPago,
  } = useQuery({
    queryKey: ['pago', tableroId],
    queryFn: () => getPago(tableroId),
    retry: false,
  })
  const sinPagos = errorConsultaPago && detalleErrorPago instanceof ApiError && detalleErrorPago.status === 404
  const errorPagoNoDisponible = errorConsultaPago && !sinPagos

  // Polling cada 3 s mientras el pago esté pendiente, hasta 2 minutos.
  const pollingRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const pollingInicio = useRef<number | null>(null)
  const [pollingAgotado, setPollingAgotado] = useState(false)

  useEffect(() => {
    const estaPendiente = pagoActual?.estado === 'pendiente'
    if (estaPendiente && !pollingRef.current) {
      pollingInicio.current = Date.now()
      setPollingAgotado(false)
      pollingRef.current = setInterval(() => {
        if (Date.now() - (pollingInicio.current ?? 0) > 120_000) {
          clearInterval(pollingRef.current!)
          pollingRef.current = null
          setPollingAgotado(true)
          return
        }
        qc.invalidateQueries({ queryKey: ['pago', tableroId] })
      }, 3000)
    }
    if (!estaPendiente && pollingRef.current) {
      clearInterval(pollingRef.current)
      pollingRef.current = null
    }
    return () => {
      if (pollingRef.current) { clearInterval(pollingRef.current); pollingRef.current = null }
    }
  }, [pagoActual?.estado, tableroId, qc])

  // Aviso por WebSocket cuando el pago se resuelve.
  useWebSocket({
    onAviso: (a: AvisoWS) => {
      if (a.id === tableroId && (a.tipo === 'pago_aprobado' || a.tipo === 'pago_rechazado')) {
        qc.invalidateQueries({ queryKey: ['pago', tableroId] })
        qc.invalidateQueries({ queryKey: ['tablero', tableroId] })
        if (a.tipo === 'pago_aprobado') {
          // Los montos se cargan en pagoActual tras la invalidación; el aviso
          // se actualiza cuando el query se resuelve (ver efecto en renderizado).
          setAviso('pago_aprobado')
        } else {
          setAviso('pago_rechazado')
        }
      }
    },
  })

  const hacerPago = useMutation({
    mutationFn: () => pagar(tableroId, { tarjeta, cupon: cupon.trim() || undefined }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pago', tableroId] })
      setMensaje('')
    },
    onError: (err) => {
      if (err instanceof ApiError) {
        if (err.status === 409) setMensaje('Ya hay un pago pendiente o aprobado para este tablero.')
        else if (err.status === 422) setMensaje('Tarjeta inválida. Usa 16 dígitos.')
        else setMensaje(err.message)
      } else setMensaje('No se pudo conectar con el servidor.')
    },
  })

  function formatTarjeta(v: string) {
    return v.replace(/\D/g, '').slice(0, 16).replace(/(.{4})/g, '$1 ').trim()
  }

  const esPro = tablero?.plan === 'pro'

  return (
    <div style={{ minHeight: '100vh', background: '#f0f4f8' }}>
      <nav style={{ background: '#2563eb', color: 'white', padding: '0 1.5rem', height: '52px', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <Link to={`/tableros/${tableroId}`} style={{ color: 'white', fontSize: '0.875rem' }}>← Volver al tablero</Link>
        <span style={{ fontWeight: 600 }}>{tablero?.titulo}</span>
      </nav>
      <main style={{ maxWidth: '480px', margin: '2rem auto', padding: '0 1rem' }}>
        <h1 style={{ fontSize: '1.5rem', fontWeight: 700, marginBottom: '1.5rem' }}>Pago de tablero</h1>

        {cargandoTablero && <p style={{ color: '#64748b' }}>Cargando tablero…</p>}
        {errorTablero && <p role="alert" style={{ color: '#b91c1c' }}>No pudimos cargar el tablero. Inténtalo de nuevo.</p>}
        {cargandoPago && <p style={{ color: '#64748b' }}>Consultando el estado del pago…</p>}
        {errorPagoNoDisponible && (
          <div role="alert" style={{ color: '#b91c1c', marginBottom: '1rem' }}>
            <p>No pudimos consultar el estado del pago. Inténtalo de nuevo.</p>
            <button onClick={() => { void recargarPago() }}>Reintentar</button>
          </div>
        )}

        {aviso && (
          <div role="status" style={{ padding: '0.75rem', borderRadius: '8px', marginBottom: '1rem', background: aviso === 'pago_aprobado' ? '#f0fdf4' : '#fef2f2', border: `1px solid ${aviso === 'pago_aprobado' ? '#86efac' : '#fca5a5'}`, color: aviso === 'pago_aprobado' ? '#15803d' : '#b91c1c' }}>
            {aviso === 'pago_aprobado' ? (
              <>
                <p style={{ margin: '0 0 0.25rem' }}>✅ ¡Pago aprobado! Tu tablero ahora es Pro.</p>
                {pagoActual && (
                  <p style={{ margin: 0, fontSize: '0.85rem' }}>
                    Precio: {pagoActual.monto} centavos
                    {pagoActual.cupon && ` · Cupón: ${pagoActual.cupon}`}
                    {pagoActual.monto !== pagoActual.monto_cobrado && ` · Descuento: ${pagoActual.monto - pagoActual.monto_cobrado} centavos`}
                    {` · Cobrado: ${pagoActual.monto_cobrado} centavos`}
                  </p>
                )}
              </>
            ) : (
              <p style={{ margin: 0 }}>❌ Pago rechazado: {pagoActual?.motivo || 'tarjeta rechazada'}.</p>
            )}
          </div>
        )}

        {esPro ? (
          <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)', textAlign: 'center' }}>
            <p style={{ fontSize: '1.25rem', marginBottom: '0.5rem' }}>✅ Tu tablero ya es Pro</p>
            <p style={{ color: '#64748b', fontSize: '0.9rem' }}>Disfruta de todas las funciones sin límite.</p>
          </div>
        ) : (
          <>
            {/* Estado del último pago */}
            {pagoActual && (
              <div style={{ background: 'white', borderRadius: '10px', padding: '1rem', marginBottom: '1rem', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
                <p style={{ fontSize: '0.875rem', color: '#64748b', marginBottom: '0.25rem' }}>Último pago:</p>
                <p style={{ fontWeight: 600 }}>
                  {/* Estado siempre en texto, nunca solo con color */}
                  Estado: <span>{pagoActual.estado === 'pendiente' ? '⏳ Pago pendiente' : pagoActual.estado === 'aprobado' ? '✅ Aprobado' : '❌ Rechazado'}</span>
                </p>
                {pagoActual.estado === 'pendiente' && !pollingAgotado && (
                  <p style={{ fontSize: '0.8rem', color: '#64748b' }}>Verificando resultado cada 3 segundos…</p>
                )}
                {pollingAgotado && (
                  <p style={{ fontSize: '0.8rem', color: '#92400e', background: '#fffbeb', padding: '0.5rem', borderRadius: '6px' }}>
                    ⚠️ El pago sigue pendiente. Puede tardar unos minutos; vuelve a revisar luego.
                  </p>
                )}
                {pagoActual.monto_cobrado > 0 && (
                  <p style={{ fontSize: '0.8rem', color: '#64748b' }}>Cobrado: {pagoActual.monto_cobrado} centavos</p>
                )}
                {pagoActual.motivo && (
                  <p style={{ fontSize: '0.8rem', color: '#dc2626' }}>Motivo: {pagoActual.motivo}</p>
                )}
              </div>
            )}
            {!cargandoTablero && !errorTablero && !cargandoPago && !errorPagoNoDisponible && !pagoActual && (
              <p style={{ color: '#64748b', fontSize: '0.875rem', marginBottom: '1rem' }}>Sin pagos registrados.</p>
            )}

            {/* Formulario de pago de prueba */}
            {!cargandoTablero && !errorTablero && !cargandoPago && !errorPagoNoDisponible && (
              <div style={{ background: 'white', borderRadius: '12px', padding: '1.5rem', boxShadow: '0 2px 8px rgba(0,0,0,0.08)' }}>
                <h2 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '1rem' }}>Pago de prueba</h2>
                <p style={{ fontSize: '0.8rem', color: '#64748b', marginBottom: '0.75rem' }}>
                  Tarjetas de demo:<br />
                  <code style={{ background: '#f1f5f9', padding: '0.1rem 0.3rem', borderRadius: '4px' }}>{TARJETA_APROBADA}</code> (se aprueba) ·{' '}
                  <code style={{ background: '#f1f5f9', padding: '0.1rem 0.3rem', borderRadius: '4px' }}>{TARJETA_RECHAZADA}</code> (se rechaza)
                </p>
                {mensaje && (
                  <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{mensaje}</p>
                )}
                <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Número de tarjeta</label>
                    <input value={tarjeta} onChange={e => setTarjeta(formatTarjeta(e.target.value))} placeholder="1234 5678 9012 3456" maxLength={19}
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', fontFamily: 'monospace', letterSpacing: '0.1em' }} />
                  </div>
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Cupón (opcional)</label>
                    <input value={cupon} onChange={e => setCupon(e.target.value.toUpperCase())} placeholder="BIENVENIDA10"
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem' }} />
                  </div>
                  <button onClick={() => hacerPago.mutate()} disabled={hacerPago.isPending || !tarjeta}
                    style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '8px', padding: '0.75rem', fontWeight: 600, opacity: hacerPago.isPending || !tarjeta ? 0.6 : 1 }}>
                    {hacerPago.isPending ? 'Procesando…' : 'Pagar (100 centavos)'}
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  )
}
