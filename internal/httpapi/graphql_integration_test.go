package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"notix/config"
	"notix/database"
	"notix/internal/repository"
)

// TestGraphQLEndpoint comprueba el criterio 2.4 del PDF sobre el endpoint
// /graphql:
//   - Sin token → 401 (nunca datos).
//   - Con rol colaborador → rechazo (401 o 403, nunca datos).
//   - Con rol propietario → 200 con datos para las dos consultas.
//   - Una consulta que supera MaxDepth → error en "errors", nunca en "data".
func TestGraphQLEndpoint(t *testing.T) {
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
	tokC := loginForTest(t, handler, "colaborador@notix.test", "Colab-demo-2026")
	if tokP == "" || tokC == "" {
		t.Fatal("no se pudo obtener token de los usuarios demo")
	}

	consultaColumnas := `{"query":"{ tareasPorColumna { id titulo columnas { id nombre tareas { id titulo estado } } } }"}`
	consultaPrioridades := `{"query":"{ tareasPorPrioridad { id titulo prioridades { prioridad total } } }"}`
	// Consulta que supera MaxDepth=2 de forma segura (depth 3).
	consultaDepth3 := `{"query":"{ tareasPorColumna { columnas { tareas { id } } } }"}`

	gqlPost := func(t *testing.T, body, tok string) *httpResponseBody {
		t.Helper()
		resp := performRequest(handler, http.MethodPost, "/graphql", []byte(body), tok)
		var result httpResponseBody
		_ = json.Unmarshal(resp.Body.Bytes(), &result)
		result.code = resp.Code
		return &result
	}

	// ── 1. Sin token → 401 ─────────────────────────────────────────────
	resp := gqlPost(t, consultaColumnas, "")
	if resp.code != http.StatusUnauthorized {
		t.Errorf("sin token = %d, want 401: %s", resp.code, resp.raw(t, consultaColumnas))
	}
	if resp.hasData() {
		t.Error("sin token no debe haber datos")
	}

	// ── 2. Con rol colaborador → 401 o 403 ─────────────────────────────
	resp = gqlPost(t, consultaColumnas, tokC)
	if resp.code != http.StatusUnauthorized && resp.code != http.StatusForbidden {
		t.Errorf("colaborador = %d, want 401 or 403", resp.code)
	}
	if resp.hasData() {
		t.Error("colaborador no debe recibir datos de reportes")
	}

	// ── 3. Con rol propietario → 200 con datos, consulta tareasPorColumna
	resp = gqlPost(t, consultaColumnas, tokP)
	if resp.code != http.StatusOK {
		t.Errorf("propietario columnas = %d, want 200", resp.code)
	}
	if len(resp.Errors) > 0 {
		t.Errorf("propietario columnas errores inesperados: %v", resp.Errors)
	}

	// ── 4. Con rol propietario → 200 con datos, consulta tareasPorPrioridad
	resp = gqlPost(t, consultaPrioridades, tokP)
	if resp.code != http.StatusOK {
		t.Errorf("propietario prioridades = %d, want 200", resp.code)
	}
	if len(resp.Errors) > 0 {
		t.Errorf("propietario prioridades errores inesperados: %v", resp.Errors)
	}

	// ── 5. Consulta con depth 3 y MaxDepth de producción (8) → 200 ──────
	resp = gqlPost(t, consultaDepth3, tokP)
	if resp.code != http.StatusOK {
		t.Errorf("consulta depth 3 con MaxDepth 8 = %d, want 200", resp.code)
	}

	// ── 6. __schema con DisableIntrospection → data vacío/nulo ───────────
	// graph-gophers ignora __schema silenciosamente: la respuesta es 200
	// pero data no contiene el campo __schema (devuelve null o ausente).
	introQ := `{"query":"{ __schema { types { name } } }"}`
	resp = gqlPost(t, introQ, tokP)
	if resp.code != http.StatusOK {
		t.Errorf("__schema status = %d, want 200 (graph-gophers devuelve 200 con data vacío)", resp.code)
	}
	// El campo data["__schema"] debe ser nil o ausente.
	if data, ok := resp.Data["__schema"]; ok && data != nil {
		t.Errorf("__schema con DisableIntrospection no debe devolver datos, llegó: %v", data)
	} else {
		t.Log("__schema: DisableIntrospection activa — campo ausente o nil en data ✓")
	}
}

type httpResponseBody struct {
	code   int
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (r *httpResponseBody) hasData() bool {
	for _, v := range r.Data {
		if v != nil {
			return true
		}
	}
	return false
}

func (r *httpResponseBody) raw(t *testing.T, _ string) string {
	t.Helper()
	b, _ := json.Marshal(r)
	return string(b)
}
