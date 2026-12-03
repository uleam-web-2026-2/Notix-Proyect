package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const origenTest = "http://localhost:5173"

func TestCORSPermitePreflight(t *testing.T) {
	handler := withCORS(origenTest, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("el preflight no debe llegar al handler")
	}))
	request := httptest.NewRequest(http.MethodOptions, "/login", nil)
	request.Header.Set("Origin", origenTest)
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)
	request.Header.Set("Access-Control-Request-Headers", "content-type")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != origenTest {
		t.Fatalf("allow-origin = %q, want %q", got, origenTest)
	}
	if got := response.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, PATCH, DELETE, OPTIONS" {
		t.Fatalf("allow-methods = %q", got)
	}
	if got := response.Header().Get("Access-Control-Allow-Headers"); got != "Authorization, Content-Type" {
		t.Fatalf("allow-headers = %q", got)
	}
}

func TestCORSRechazaOrigenAjeno(t *testing.T) {
	handler := withCORS(origenTest, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodOptions, "/login", nil)
	request.Header.Set("Origin", "http://otro-origen.test")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("allow-origin = %q, no debería tener permiso CORS", got)
	}
}

// TestCORSEnRespuestaError verifica que respuestas no-200 (401, 403, 500)
// también llevan Access-Control-Allow-Origin cuando el origen coincide.
func TestCORSEnRespuestaError(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError} {
		status := status
		t.Run(http.StatusText(status), func(t *testing.T) {
			handler := withCORS(origenTest, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))
			req := httptest.NewRequest(http.MethodGet, "/tableros", nil)
			req.Header.Set("Origin", origenTest)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origenTest {
				t.Fatalf("status %d: allow-origin = %q, want %q", status, got, origenTest)
			}
		})
	}
}

// TestCORSNormalizaBarraFinal verifica que un origen con barra final coincide
// con el origen sin barra configurado.
func TestCORSNormalizaBarraFinal(t *testing.T) {
	// Configurar sin barra, pedir con barra: deben coincidir.
	handler := withCORS(origenTest, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/tableros", nil)
	req.Header.Set("Origin", origenTest+"/")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origenTest {
		t.Fatalf("allow-origin = %q, want %q (normalización de barra)", got, origenTest)
	}
}

// TestCORSPreflightNoLlegaAlHandler garantiza que OPTIONS no pasa al handler.
func TestCORSPreflightNoLlegaAlHandler(t *testing.T) {
	handler := withCORS(origenTest, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("OPTIONS no debe llegar al handler")
	}))
	req := httptest.NewRequest(http.MethodOptions, "/tableros", nil)
	req.Header.Set("Origin", origenTest)
	req.Header.Set("Access-Control-Request-Method", http.MethodGet)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}
