import { useState, useEffect, useRef } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { getTablero } from '@/api/tableros'
import { pagar, getPago, confirmarPago } from '@/api/pagos'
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
  const [metodo, setMetodo] = useState<'tarjeta' | 'deuna' | 'efectivo'>('tarjeta')
  const [tarjeta, setTarjeta] = useState('')
  const [cvc, setCvc] = useState('')
  const [vencimiento, setVencimiento] = useState('')          // "MM/AA"
  const [errorVencimiento, setErrorVencimiento] = useState('')
  const [cupon, setCupon] = useState(obtenerRef() ? 'BIENVENIDA10' : '')
  const [comprobante, setComprobante] = useState('')
  const [mensaje, setMensaje] = useState('')
  const [aviso, setAviso] = useState<'pago_aprobado' | 'pago_rechazado' | ''>('')

  // Monto base y descuento visual (el descuento real lo calcula el backend)
  const MONTO_BASE = 100 // centavos
  const DESCUENTO_CUPON = 10 // centavos para BIENVENIDA10
  const cuponValido = cupon.trim().toUpperCase() === 'BIENVENIDA10'
  const montoEstimado = cuponValido ? MONTO_BASE - DESCUENTO_CUPON : MONTO_BASE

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
    mutationFn: () => pagar(tableroId, { metodo, tarjeta: metodo === 'tarjeta' ? tarjeta : undefined, cupon: cupon.trim() || undefined }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pago', tableroId] })
      setMensaje('')
    },
    onError: (err) => {
      if (err instanceof ApiError) {
        if (err.status === 409) setMensaje('Ya hay un pago pendiente o aprobado para este tablero.')
        else if (err.status === 422 && metodo === 'tarjeta') setMensaje('Tarjeta inválida. Usa 16 dígitos.')
        else setMensaje(err.message)
      } else setMensaje('No se pudo conectar con el servidor.')
    },
  })

  const confirmar = useMutation({
    mutationFn: () => confirmarPago(tableroId, comprobante.trim()),
    onSuccess: () => {
      setComprobante('')
      setMensaje('Pago confirmado.')
      setAviso('pago_aprobado')
      qc.invalidateQueries({ queryKey: ['pago', tableroId] })
      qc.invalidateQueries({ queryKey: ['tablero', tableroId] })
    },
    onError: (err) => setMensaje(err instanceof ApiError ? err.message : 'No se pudo confirmar el pago.'),
  })

  function formatTarjeta(v: string) {
    return v.replace(/\D/g, '').slice(0, 16).replace(/(.{4})/g, '$1 ').trim()
  }

  // Vencimiento: formato MM/AA, solo acepta mes 01-12 y año >= año actual
  function formatVencimiento(v: string) {
    const digits = v.replace(/\D/g, '').slice(0, 4)
    if (digits.length <= 2) return digits
    return digits.slice(0, 2) + '/' + digits.slice(2)
  }

  function validarVencimiento(v: string): string {
    const match = v.match(/^(\d{2})\/(\d{2})$/)
    if (!match) return 'Formato inválido. Usa MM/AA.'
    const mes = parseInt(match[1], 10)
    const anio = 2000 + parseInt(match[2], 10)
    if (mes < 1 || mes > 12) return 'El mes debe estar entre 01 y 12.'
    const hoy = new Date()
    const expiry = new Date(anio, mes - 1, 1)
    // Es válida si el mes de vencimiento es este mes o posterior
    if (expiry < new Date(hoy.getFullYear(), hoy.getMonth(), 1))
      return 'La tarjeta está vencida.'
    return ''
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
                {pagoActual.referencia && <p style={{ fontSize: '0.85rem' }}>Referencia: <code>{pagoActual.referencia}</code></p>}
                {pagoActual.expira_en && <p style={{ fontSize: '0.85rem' }}>Vence: {new Date(pagoActual.expira_en).toLocaleString()}</p>}
                {pagoActual.estado === 'pendiente' && (pagoActual.metodo === 'efectivo' || pagoActual.metodo === 'deuna') && (
                  <div style={{ borderTop: '1px solid #e2e8f0', marginTop: '0.75rem', paddingTop: '0.75rem' }}>
                    <p style={{ fontSize: '0.85rem' }}>
                      {pagoActual.metodo === 'efectivo'
                        ? 'Pago en efectivo: confirma cuando hayas recibido el pago. No requiere comprobante.'
                        : 'DeUna simulado: registra el número del comprobante para confirmar.'}
                    </p>
                    {pagoActual.metodo === 'deuna' && (
                      <input value={comprobante} onChange={e => setComprobante(e.target.value)} maxLength={120}
                        placeholder="Número de comprobante"
                        aria-label="Número de comprobante DeUna"
                        style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', marginBottom: '0.5rem' }} />
                    )}
                    <button onClick={() => confirmar.mutate()} disabled={confirmar.isPending || (pagoActual.metodo === 'deuna' && !comprobante.trim())}
                      style={{ background: '#15803d', color: 'white', border: 0, borderRadius: '6px', padding: '0.55rem 0.8rem', cursor: 'pointer' }}>
                      {confirmar.isPending ? 'Confirmando…' : 'Confirmar pago'}
                    </button>
                  </div>
                )}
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
                <h2 style={{ fontSize: '1rem', fontWeight: 600, marginBottom: '0.25rem' }}>Pago de prueba</h2>
                {/* Aviso de simulación */}
                <div style={{ background: '#fffbeb', border: '1px solid #fcd34d', borderRadius: '6px', padding: '0.5rem 0.75rem', marginBottom: '0.75rem', fontSize: '0.78rem', color: '#92400e' }}>
                  ⚠️ Pagos de demostración; no se procesa dinero real.
                </div>
                <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }} htmlFor="metodo-pago">Método de pago</label>
                <select id="metodo-pago" value={metodo} onChange={e => setMetodo(e.target.value as 'tarjeta' | 'deuna' | 'efectivo')}
                  style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.6rem', marginBottom: '0.75rem' }}>
                  <option value="tarjeta">Tarjeta (simulada)</option>
                  <option value="deuna">DeUna (simulado)</option>
                  <option value="efectivo">Efectivo</option>
                </select>
                {metodo === 'deuna' && <p style={{ fontSize: '0.85rem', color: '#475569' }}>Se generará una referencia simulada. Luego podrás ingresar el comprobante para confirmar.</p>}
                {metodo === 'efectivo' && <p style={{ fontSize: '0.85rem', color: '#475569' }}>La solicitud quedará pendiente por dos horas y podrás confirmarla sin comprobante.</p>}
                {metodo === 'tarjeta' && <p style={{ fontSize: '0.8rem', color: '#64748b', marginBottom: '0.75rem' }}>
                  Tarjetas de simulación:<br />
                  <code style={{ background: '#f1f5f9', padding: '0.1rem 0.3rem', borderRadius: '4px' }}>{TARJETA_APROBADA}</code> → aprobado ·{' '}
                  <code style={{ background: '#f1f5f9', padding: '0.1rem 0.3rem', borderRadius: '4px' }}>{TARJETA_RECHAZADA}</code> → rechazado<br />
                  CVC: cualquier número de 3 dígitos. Vencimiento: cualquier fecha futura.
                </p>}
                {mensaje && (
                  <p role="alert" style={{ color: '#b91c1c', fontSize: '0.875rem', marginBottom: '0.75rem' }}>{mensaje}</p>
                )}
                <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
                  {/* Datos de tarjeta, solo para ese método */}
                  {metodo === 'tarjeta' && <>
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Número de tarjeta</label>
                    <input value={tarjeta} onChange={e => setTarjeta(formatTarjeta(e.target.value))}
                      placeholder="1234 5678 9012 3456" maxLength={19} autoComplete="cc-number"
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', fontFamily: 'monospace', letterSpacing: '0.1em' }} />
                  </div>
                  {/* Vencimiento + CVC en fila */}
                  <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.75rem' }}>
                    <div>
                      <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Válida hasta</label>
                      <input value={vencimiento}
                        onChange={e => {
                          const v = formatVencimiento(e.target.value)
                          setVencimiento(v)
                          if (v.length === 5) setErrorVencimiento(validarVencimiento(v))
                          else setErrorVencimiento('')
                        }}
                        placeholder="MM/AA" maxLength={5} autoComplete="cc-exp"
                        style={{ width: '100%', border: `1px solid ${errorVencimiento ? '#fca5a5' : '#cbd5e1'}`, borderRadius: '6px', padding: '0.5rem 0.75rem', fontFamily: 'monospace' }} />
                      {errorVencimiento && <p style={{ color: '#b91c1c', fontSize: '0.75rem', marginTop: '0.2rem' }}>{errorVencimiento}</p>}
                    </div>
                    <div>
                      <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>CVC</label>
                      <input value={cvc} onChange={e => setCvc(e.target.value.replace(/\D/g, '').slice(0, 4))}
                        placeholder="123" maxLength={4} autoComplete="cc-csc"
                        style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem', fontFamily: 'monospace', letterSpacing: '0.15em' }} />
                    </div>
                  </div>
                  </>}
                  {/* Cupón */}
                  <div>
                    <label style={{ display: 'block', fontSize: '0.875rem', fontWeight: 500, marginBottom: '0.25rem' }}>Cupón (opcional)</label>
                    <input value={cupon} onChange={e => setCupon(e.target.value.toUpperCase())} placeholder="BIENVENIDA10"
                      style={{ width: '100%', border: '1px solid #cbd5e1', borderRadius: '6px', padding: '0.5rem 0.75rem' }} />
                    {cuponValido && (
                      <p style={{ fontSize: '0.78rem', color: '#15803d', marginTop: '0.25rem' }}>
                        ✓ Cupón aplicado: descuento de {DESCUENTO_CUPON} centavos
                      </p>
                    )}
                  </div>
                  {/* Resumen del monto */}
                  <div style={{ background: '#f8fafc', borderRadius: '8px', padding: '0.75rem', fontSize: '0.875rem' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <span style={{ color: '#64748b' }}>Precio base</span>
                      <span>{MONTO_BASE} centavos</span>
                    </div>
                    {cuponValido && (
                      <div style={{ display: 'flex', justifyContent: 'space-between', color: '#15803d' }}>
                        <span>Descuento ({cupon.trim()})</span>
                        <span>− {DESCUENTO_CUPON} centavos</span>
                      </div>
                    )}
                    <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 700, borderTop: '1px solid #e2e8f0', marginTop: '0.5rem', paddingTop: '0.5rem' }}>
                      <span>Total estimado</span>
                      <span>{montoEstimado} centavos</span>
                    </div>
                  </div>
                  {/* Botón pagar */}
                  <button
                    onClick={() => {
                      // Validar vencimiento antes de enviar
                      if (vencimiento.length === 5) {
                        const err = validarVencimiento(vencimiento)
                        if (err) { setErrorVencimiento(err); return }
                      }
                      hacerPago.mutate()
                    }}
                    disabled={hacerPago.isPending || pagoActual?.estado === 'pendiente' || (metodo === 'tarjeta' && (!tarjeta || !cvc || !vencimiento || !!errorVencimiento))}
                    style={{ background: '#2563eb', color: 'white', border: 'none', borderRadius: '8px', padding: '0.75rem', fontWeight: 600, opacity: (hacerPago.isPending || pagoActual?.estado === 'pendiente' || (metodo === 'tarjeta' && (!tarjeta || !cvc || !vencimiento || !!errorVencimiento))) ? 0.6 : 1, cursor: 'pointer' }}>
                    {hacerPago.isPending ? 'Procesando…' : `Solicitar pago: ${metodo} · ${montoEstimado} centavos${cuponValido ? ' (con descuento)' : ''}`}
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
