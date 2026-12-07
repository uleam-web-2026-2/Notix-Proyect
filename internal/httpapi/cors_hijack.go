package httpapi

import (
"bufio"
"errors"
"net"
"net/http"
)

// corsHijacker: el envoltorio del CORS debe seguir permitiendo que el
// WebSocket secuestre (hijack) la conexión. Sin esto, toda conexión WS
// desde el origen legítimo del cliente moría en 501 (y el navegador la
// reportaba como 1006): el websocket.Accept necesita http.Hijacker y el
// envoltorio solo exponía http.ResponseWriter.
func (cw *corsWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
if hj, ok := cw.ResponseWriter.(http.Hijacker); ok {
// La cabecera del CORS ya no importa aquí: el upgrade es 101,
// el navegador no la exige para WebSocket.
return hj.Hijack()
}
return nil, nil, errors.New("el ResponseWriter no soporta Hijack")
}

// Flush: el envoltorio también respeta http.Flusher si el original lo trae.
func (cw *corsWriter) Flush() {
if fl, ok := cw.ResponseWriter.(http.Flusher); ok {
fl.Flush()
}
}
