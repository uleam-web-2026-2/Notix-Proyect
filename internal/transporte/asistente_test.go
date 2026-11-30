package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"notix/internal/asistente"
	"notix/internal/models"
	"notix/internal/services"
)

type modeloFijoIA struct{ tarda time.Duration }

func (m modeloFijoIA) Completar(ctx context.Context, _, _ string) (string, error) {
	select {
	case <-time.After(m.tarda):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return `{"entendido": true, "columna_id": 1, "titulo": "Tarea sugerida", "contenido": ""}`, nil
}

func columnasDePrueba(_ uint) func() ([]models.Columna, error) {
	return func() ([]models.Columna, error) {
		return []models.Columna{
			{ID: 1, Nombre: "Por hacer", Tablero: models.Tablero{Titulo: "Test"}},
		}, nil
	}
}

func rutasDelAsistenteIA(m asistente.Modelo, limite int) http.Handler {
	mux := http.NewServeMux()
	RegistrarRutasAsistente(mux, authenticadorDePrueba{tokens: map[string]services.TokenClaims{
		"ana": {UserID: 1, Role: models.RolColaborador},
		"eva": {UserID: 2, Role: models.RolColaborador},
	}}, &AsistenteHTTP{
		Modelo:     m,
		Espera:     300 * time.Millisecond,
		Limite:     limite,
		ColumnasDe: columnasDePrueba,
	})
	return mux
}

func pedirAlAsistenteIA(t *testing.T, h http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()
	p := httptest.NewRequest("POST", "/tareas/interpretar", strings.NewReader(`{"texto": "el viernes entregar el informe"}`))
	p.Header.Set("Authorization", "Bearer "+token)
	g := httptest.NewRecorder()
	h.ServeHTTP(g, p)
	return g
}

func TestPasadoElLimiteDeLaIA429PorUsuario(t *testing.T) {
	h := rutasDelAsistenteIA(modeloFijoIA{}, 3)
	for i := 1; i <= 3; i++ {
		if g := pedirAlAsistenteIA(t, h, "ana"); g.Code != http.StatusOK {
			t.Fatalf("llamada %d de ana: %d %s", i, g.Code, g.Body)
		}
	}
	if g := pedirAlAsistenteIA(t, h, "ana"); g.Code != http.StatusTooManyRequests {
		t.Fatalf("la cuarta de ana tenía que dar 429 y dio %d", g.Code)
	}
	// El límite es de cada usuario: eva todavía puede.
	if g := pedirAlAsistenteIA(t, h, "eva"); g.Code != http.StatusOK {
		t.Fatalf("eva: %d", g.Code)
	}
}

func TestConElModeloLentoRespondeATiempoConUnMensaje(t *testing.T) {
	h := rutasDelAsistenteIA(modeloFijoIA{tarda: time.Minute}, 10)
	inicio := time.Now()
	g := pedirAlAsistenteIA(t, h, "ana")
	if g.Code != http.StatusServiceUnavailable || !strings.Contains(g.Body.String(), "formulario a mano") {
		t.Fatalf("%d %s", g.Code, g.Body)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Fatalf("tardó %v", time.Since(inicio))
	}
}

func TestElAsistenteSinTokenResponde401(t *testing.T) {
	h := rutasDelAsistenteIA(modeloFijoIA{}, 10)
	g := httptest.NewRecorder()
	h.ServeHTTP(g, httptest.NewRequest("POST", "/tareas/interpretar", strings.NewReader(`{}`)))
	if g.Code != http.StatusUnauthorized {
		t.Fatalf("%d", g.Code)
	}
}
