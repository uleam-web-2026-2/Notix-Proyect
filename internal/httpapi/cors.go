package httpapi

import "net/http"

// withCORS aplica CORS para un único origen. Nunca usa *.
// El origen viene de la variable de entorno CORS_ORIGEN (valor por
// defecto: http://localhost:5173). Si la petición llega desde un origen
// distinto, no se añade Access-Control-Allow-Origin y el navegador rechaza
// la respuesta por cuenta propia.
func withCORS(origen string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != origen {
			next.ServeHTTP(w, r)
			return
		}
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", origen)
		header.Add("Vary", "Origin")
		if r.Method == http.MethodOptions {
			header.Add("Vary", "Access-Control-Request-Method")
			header.Add("Vary", "Access-Control-Request-Headers")
			header.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
			header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			header.Set("Access-Control-Max-Age", "300")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
