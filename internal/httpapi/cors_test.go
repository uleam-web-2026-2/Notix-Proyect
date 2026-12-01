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
	if got := response.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, PATCH, DELETE" {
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
