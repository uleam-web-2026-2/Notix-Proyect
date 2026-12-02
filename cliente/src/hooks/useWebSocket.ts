import { useEffect, useRef, useCallback } from 'react'
import { obtenerToken } from '@/store/auth'
import type { AvisoWS } from '@/types/api'

const API_URL = import.meta.env.VITE_API_URL as string

// Convierte https://... en wss://... (o http → ws).
function wsURL(): string {
  return API_URL.replace(/^https/, 'wss').replace(/^http/, 'ws') + '/ws'
}

interface Opciones {
  onAviso: (aviso: AvisoWS) => void
  activo?: boolean
}

/** Abre una conexión WebSocket autenticada y llama a onAviso por cada mensaje.
 *  Se reconecta automáticamente con backoff simple si la conexión cae. */
export function useWebSocket({ onAviso, activo = true }: Opciones) {
  const wsRef = useRef<WebSocket | null>(null)
  const intentosRef = useRef(0)
  const onAvisoRef = useRef(onAviso)
  onAvisoRef.current = onAviso

  const conectar = useCallback(() => {
    const tok = obtenerToken()
    if (!tok || !activo) return

    const url = `${wsURL()}?token=${encodeURIComponent(tok)}`
    const ws = new WebSocket(url)
    wsRef.current = ws

    ws.onmessage = (e) => {
      try {
        const aviso = JSON.parse(e.data) as AvisoWS
        onAvisoRef.current(aviso)
      } catch { /* mensaje no JSON, ignorar */ }
    }

    ws.onclose = () => {
      wsRef.current = null
      if (!activo) return
      // Backoff exponencial: 1s, 2s, 4s, 8s, máximo 16s.
      const espera = Math.min(1000 * Math.pow(2, intentosRef.current), 16000)
      intentosRef.current++
      setTimeout(conectar, espera)
    }

    ws.onopen = () => { intentosRef.current = 0 }
  }, [activo])

  useEffect(() => {
    if (!activo) return
    conectar()
    return () => {
      wsRef.current?.close()
      wsRef.current = null
    }
  }, [conectar, activo])
}
