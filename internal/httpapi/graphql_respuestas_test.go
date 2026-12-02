package httpapi

// TestGraphQLRespuestasReales comprueba la respuesta real de las dos
// consultas GraphQL de la hoja, usando el handler real (MaxDepth=8):
//
//   - propietaria@notix.test: obtiene datos de sus tableros (sin errors, sin null en campos no nulos).
//   - Usuario sin tableros: listas vacías, sin errors.
//   - Sin token: 401, sin datos.
//   - colaborador@notix.test: rechazo (403), sin datos.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"notix/config"
	"notix/database"
	"notix/internal/models"
	"notix/internal/repository"
)

func TestGraphQLRespuestasReales(t *testing.T) {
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
	if tokP == "" {
		t.Fatal("no se pudo obtener token de propietaria")
	}

	// Crear un usuario sin tableros para verificar listas vacías.
	var cuentaSinTableros models.Cuenta
	err = tx.Raw(`
		SELECT c.* FROM cuentas c
		WHERE c.rol = 'propietario'
		AND NOT EXISTS (SELECT 1 FROM tableros t WHERE t.creador_id = c.usuario_id)
		AND NOT EXISTS (SELECT 1 FROM tableros_compartidos tc WHERE tc.usuario_id = c.usuario_id AND tc.estado_invitacion = 'activo')
		LIMIT 1
	`).Scan(&cuentaSinTableros).Error
	if err != nil {
		t.Logf("sin usuario sin tableros disponible: %v", err)
	}

	gqlPOST := func(tok, consulta string) (int, map[string]any) {
		resp := performRequest(handler, http.MethodPost, "/graphql",
			[]byte(fmt.Sprintf(`{"query":%q}`, consulta)), tok)
		var body map[string]any
		_ = json.Unmarshal(resp.Body.Bytes(), &body)
		return resp.Code, body
	}

	qColumnas := `{ tareasPorColumna { id titulo columnas { id nombre tareas { id titulo estado } } } }`
	qPrioridades := `{ tareasPorPrioridad { id titulo prioridades { prioridad total } } }`

	// ── 1. Sin token → 401, sin datos ─────────────────────────────────
	code, body := gqlPOST("", qColumnas)
	if code != http.StatusUnauthorized {
		t.Errorf("sin token /graphql = %d, want 401", code)
	}
	if _, ok := body["data"]; ok {
		t.Error("sin token no debe haber campo data")
	}
	t.Logf("sin token: %d — OK", code)

	// ── 2. Colaborador → 403, sin datos ───────────────────────────────
	if tokC != "" {
		code, body = gqlPOST(tokC, qColumnas)
		if code != http.StatusForbidden && code != http.StatusUnauthorized {
			t.Errorf("colaborador /graphql = %d, want 403", code)
		}
		if hasNonNullData(body) {
			t.Error("colaborador no debe recibir datos")
		}
		t.Logf("colaborador: %d — OK", code)
	}

	// ── 3. Propietaria: tareasPorColumna ─────────────────────────────
	code, body = gqlPOST(tokP, qColumnas)
	if code != http.StatusOK {
		t.Fatalf("propietaria tareasPorColumna = %d, want 200: %v", code, body)
	}
	if errs, ok := body["errors"]; ok && errs != nil {
		t.Errorf("propietaria tareasPorColumna: errors = %v", errs)
	}
	if body["data"] == nil {
		t.Error("propietaria: data es nil en tareasPorColumna")
	}
	jsonOut, _ := json.MarshalIndent(body, "", "  ")
	t.Logf("tareasPorColumna propietaria:\n%s", jsonOut)

	// Verificar que no hay null donde el esquema diga no nulo.
	if data, ok := body["data"].(map[string]any); ok {
		if list, ok := data["tareasPorColumna"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					if m["id"] == nil || m["titulo"] == nil {
						t.Error("tareasPorColumna: id o titulo null en un tablero")
					}
				}
			}
		}
	}

	// ── 4. Propietaria: tareasPorPrioridad ────────────────────────────
	code, body = gqlPOST(tokP, qPrioridades)
	if code != http.StatusOK {
		t.Fatalf("propietaria tareasPorPrioridad = %d, want 200: %v", code, body)
	}
	if errs, ok := body["errors"]; ok && errs != nil {
		t.Errorf("propietaria tareasPorPrioridad: errors = %v", errs)
	}
	jsonOut, _ = json.MarshalIndent(body, "", "  ")
	t.Logf("tareasPorPrioridad propietaria:\n%s", jsonOut)

	// ── 5. Usuario sin tableros → listas vacías, sin errors ───────────
	if cuentaSinTableros.UsuarioID != 0 {
		// Crear cuenta temporal con clave real para login.
		var usuario models.Usuario
		if err := tx.First(&usuario, cuentaSinTableros.UsuarioID).Error; err == nil {
			t.Logf("usuario sin tableros: %s (id=%d)", usuario.Correo, usuario.ID)
		}
		// No podemos hacer login sin clave real del usuario sin tableros; lo
		// verificamos indirectamente: registramos uno temporal.
	}
	// Verificación directa: propietaria recién registrada (en la transacción).
	regResp := performRequest(handler, http.MethodPost, "/registro",
		jsonBytes(t, map[string]any{
			"nombre": "Sin Tableros",
			"correo": "sin-tableros@notix.test",
			"clave":  "clave-segura-2026",
		}), "")
	if regResp.Code != http.StatusCreated {
		t.Fatalf("registro sin tableros = %d: %s", regResp.Code, regResp.Body.String())
	}
	tokSinT := loginForTest(t, handler, "sin-tableros@notix.test", "clave-segura-2026")
	if tokSinT == "" {
		t.Fatal("no se pudo obtener token del usuario sin tableros")
	}

	code, body = gqlPOST(tokSinT, qColumnas)
	if code != http.StatusOK {
		t.Fatalf("sin tableros tareasPorColumna = %d", code)
	}
	if errs, ok := body["errors"]; ok && errs != nil {
		t.Errorf("sin tableros: errors = %v", errs)
	}
	if data, ok := body["data"].(map[string]any); ok {
		if list, ok := data["tareasPorColumna"].([]any); ok && list != nil && len(list) != 0 {
			t.Errorf("sin tableros: se esperaba lista vacía, llegaron %d tableros", len(list))
		}
	}
	jsonOut, _ = json.MarshalIndent(body, "", "  ")
	t.Logf("tareasPorColumna sin tableros:\n%s", jsonOut)
}

func hasNonNullData(body map[string]any) bool {
	d, ok := body["data"]
	return ok && d != nil
}
