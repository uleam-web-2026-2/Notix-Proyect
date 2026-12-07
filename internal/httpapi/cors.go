package httpapi

import (
	"net/http"
	"strings"
)

// withCORS aplica CORS para un único origen. Nunca usa *.
// El origen viene de la variable de entorno CORS_ORIGEN (valor por
// defecto: http://localhost:5173). Si la petición llega desde un origen
// distinto, no se añade Access-Control-Allow-Origin y el navegador rechaza
// la respuesta por cuenta propia.
//
// Cambios respecto a la versión anterior:
//   - Normaliza el origen (elimina barra final) antes de comparar.
//   - Responde OPTIONS con 204 antes de llegar al handler.
//   - Añade Access-Control-Allow-Origin en TODAS las respuestas (200,
//     401, 403, 422, 500, etc.) cuando el origen coincide, usando
//     http.ResponseWriter envolvente que inyecta la cabecera al escribir.
//   - OPTIONS queda en Access-Control-Allow-Methods.
func withCORS(origen string, next http.Handler) http.Handler {
	// Normalizar: quitar barra final para que https://host.com/ == https://host.com
	origen = strings.TrimRight(origen, "/")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// El WebSocket no pasa por el CORS del navegador: su handshake valida
		// el Origin el propio manejador (OriginPatterns). Ademas el envoltorio
		// de abajo rompia el upgrade (avisos que no llegaban), asi que las
		// conexiones de upgrade van directo, sin envolver.
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)
			return
		}
		reqOrigen := strings.TrimRight(r.Header.Get("Origin"), "/")
		if reqOrigen != origen {
			next.ServeHTTP(w, r)
			return
		}

		// Preflight OPTIONS: responder antes del router/handler.
		if r.Method == http.MethodOptions {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origen)
			h.Add("Vary", "Origin")
			h.Add("Vary", "Access-Control-Request-Method")
			h.Add("Vary", "Access-Control-Request-Headers")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Max-Age", "300")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Para todas las demás peticiones, envolver el writer para que
		// Access-Control-Allow-Origin se inyecte en el primer WriteHeader,
		// ya sea 200, 401, 403, 422 o 500.
		cw := &corsWriter{ResponseWriter: w, origen: origen}
		next.ServeHTTP(cw, r)
		// Si el handler nunca llamó WriteHeader ni Write (raro), aseguramos
		// que la cabecera quede.
		cw.injectOnce()
	})
}

// corsWriter envuelve http.ResponseWriter e inyecta ACAO antes del primer
// WriteHeader o Write.
type corsWriter struct {
	http.ResponseWriter
	origen    string
	injected  bool
}

func (cw *corsWriter) injectOnce() {
	if !cw.injected {
		cw.injected = true
		h := cw.ResponseWriter.Header()
		h.Set("Access-Control-Allow-Origin", cw.origen)
		h.Add("Vary", "Origin")
	}
}

func (cw *corsWriter) WriteHeader(code int) {
	cw.injectOnce()
	cw.ResponseWriter.WriteHeader(code)
}

func (cw *corsWriter) Write(b []byte) (int, error) {
	cw.injectOnce()
	return cw.ResponseWriter.Write(b)
}
