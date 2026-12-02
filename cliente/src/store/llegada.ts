// Guarda la fecha de primera llegada con ?ref= en sessionStorage.
// Solo se guarda la primera vez; las visitas siguientes no la sobreescriben.
// El valor se envía como llegada_en al registrarse.

const LLEGADA_KEY = 'notix_llegada'
const REF_KEY = 'notix_ref'

// Patrón válido de ref (igual que el backend).
const REF_VALIDO = /^[a-z0-9_-]{1,40}$/

export function limpiarRef(ref: string): string {
  const r = ref.trim().toLowerCase()
  return REF_VALIDO.test(r) ? r : ''
}

/** Registra la llegada si hay ?ref= en la URL. Solo la primera vez. */
export function registrarLlegadaSiHayRef() {
  const params = new URLSearchParams(window.location.search)
  const rawRef = params.get('ref')
  if (!rawRef) return

  const ref = limpiarRef(rawRef)
  if (!ref) return // ref inválido: no guardar

  // Solo guarda si no hay una llegada previa.
  if (!sessionStorage.getItem(LLEGADA_KEY)) {
    sessionStorage.setItem(LLEGADA_KEY, new Date().toISOString())
    sessionStorage.setItem(REF_KEY, ref)
  }
}

export function obtenerLlegada(): { ref: string; llegada_en: string } | null {
  const llegada = sessionStorage.getItem(LLEGADA_KEY)
  const ref = sessionStorage.getItem(REF_KEY)
  if (!llegada || !ref) return null
  return { ref, llegada_en: llegada }
}

export function obtenerRef(): string {
  return sessionStorage.getItem(REF_KEY) ?? ''
}
