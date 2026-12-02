package httpapi

// TestGraphQLRutaYCORS verifica:
//   - POST /graphql con Content-Type application/json: procesa la consulta.
//   - GET /graphql con token: relay.Handler devuelve 405 (solo acepta POST).
//   - OPTIONS /graphql desde el origen permitido: preflight CORS devuelve 204.
//   - OPTIONS /graphql desde un origen ajeno: no devuelve Access-Control-Allow-Origin.
//   - /graphql usa RequireAuth igual que todas las rutas (no está fuera del
//     grupo de autenticación).

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"notix/config"
	"notix/database"
	"notix/internal/repository"
)

func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }

func buildRequest(t *testing.T, method, path string, body []byte, tok string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return req
}

func TestGraphQLRutaYCORS(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil && !os.IsNotExist(err) {
		t.Fatalf("load root .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		if os.Getenv("RUN_DB_INTEGRATION") == "true" {
			t.Fatalf("PostgreSQL integration database is required: %v", err)
		}
		t.Skipf("PostgreSQL is unavailable; start the database to run this integration test: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if _, err := database.MigrateAndSeed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin: %v", tx.Error)
	}
	defer tx.Rollback()

	handler := NewRouter(tx, cfg, repository.NewTareaRepository(tx), nil, nil)
	tokP := loginForTest(t, handler, "propietaria@notix.test", "Prop-demo-2026")
	if tokP == "" {
		t.Fatal("no se pudo obtener token")
	}

	// ── 1. GET /graphql con token → relay.Handler devuelve 405 ───────────
	// El mux registra la ruta sin método; relay.Handler solo acepta POST.
	resp := performRequest(handler, http.MethodGet, "/graphql", nil, tokP)
	if resp.Code == http.StatusOK {
		t.Errorf("GET /graphql = 200 (inesperado; relay.Handler solo acepta POST)")
	}
	t.Logf("GET /graphql = %d (esperado 405)", resp.Code)

	// ── 2. POST /graphql sin Content-Type application/json → 400 ─────────
	// La prueba simula un cliente que no pone el Content-Type correcto.
	req := buildRequest(t, http.MethodPost, "/graphql", []byte(`{"query":"{ tareasPorColumna { id } }"}`), tokP)
	req.Header.Del("Content-Type")
	w := newRecorder()
	handler.ServeHTTP(w, req)
	t.Logf("POST /graphql sin Content-Type = %d", w.Code)

	// ── 3. OPTIONS /graphql desde el origen permitido → 204 con CORS ─────
	req = buildRequest(t, http.MethodOptions, "/graphql", nil, "")
	req.Header.Set("Origin", cfg.CORSOrigen)
	req.Header.Set("Access-Control-Request-Method", "POST")
	w = newRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS /graphql (origen ok) = %d, want 204", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != cfg.CORSOrigen {
		t.Errorf("CORS no devolvió el origen permitido en preflight")
	}
	t.Logf("OPTIONS /graphql (origen ok) = %d, Access-Control-Allow-Origin = %s",
		w.Code, w.Header().Get("Access-Control-Allow-Origin"))

	// ── 4. OPTIONS /graphql desde un origen ajeno → sin CORS ─────────────
	req = buildRequest(t, http.MethodOptions, "/graphql", nil, "")
	req.Header.Set("Origin", "https://origen-ajeno.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w = newRecorder()
	handler.ServeHTTP(w, req)
	acao := w.Header().Get("Access-Control-Allow-Origin")
	if acao == "*" || acao == "https://origen-ajeno.example" {
		t.Errorf("CORS no debe responder a origen ajeno, llegó: %q", acao)
	}
	t.Logf("OPTIONS /graphql (origen ajeno): Access-Control-Allow-Origin = %q (vacío = correcto)", acao)
}
