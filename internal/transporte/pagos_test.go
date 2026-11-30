package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"notix/internal/tableros"
)

// Las rutas del pago piden sesión, como las demás.
func TestRutasDePagoSinTokenResponden401(t *testing.T) {
	mux := http.NewServeMux()
	svc := tableros.NuevoServicio(nil)
	RutasDePago(mux, authenticadorDePrueba{}, svc)

	for _, metodo := range []string{"GET", "POST"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(metodo, "/tableros/1/pago", strings.NewReader(`{}`)))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s /tableros/1/pago sin token: se esperaba 401 y llegó %d", metodo, rec.Code)
		}
	}
}
