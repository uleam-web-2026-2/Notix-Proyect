package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"notix/config"
	"notix/database"
	"notix/internal/models"
	"notix/internal/repository"
)

// TestFase4Rutas comprueba las exigencias del PDF sobre las rutas nuevas:
//   - GET da 200 con token correcto.
//   - POST con {} da 400 o 422.
//   - DELETE funciona sobre un registro creado por el test.
//   - PATCH /tareas/{id} con {"estado":…} da 400 (campo desconocido).
//   - Colaborador no puede cambiar estado por PATCH /tareas/{id} ni por
//     /tareas/{id}/estado (403).
//   - Mover a columna de otro tablero da 422.
func TestFase4Rutas(t *testing.T) {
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

	// Usar los usuarios de la demo (claves reales). MigrateAndSeed es idempotente.
	_, err = database.MigrateAndSeed(db)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin: %v", tx.Error)
	}
	defer tx.Rollback()

	// Buscar usuario demo propietario (propietaria@notix.test)
	var duenoCuenta models.Cuenta
	if err := tx.Where("correo = ?", "propietaria@notix.test").Preload("Usuario").First(&duenoCuenta).Error; err != nil {
		t.Fatalf("buscar propietaria: %v", err)
	}
	var colabCuenta models.Cuenta
	if err := tx.Where("correo = ?", "colaborador@notix.test").Preload("Usuario").First(&colabCuenta).Error; err != nil {
		t.Fatalf("buscar colaborador: %v", err)
	}

	// Crear tablero, columnas y tarea de prueba para esta transacción.
	tablero := models.Tablero{Titulo: "Tablero Fase4 Test", Plan: models.PlanPrueba, CreadorID: duenoCuenta.UsuarioID}
	if err := tx.Create(&tablero).Error; err != nil {
		t.Fatal(err)
	}
	col1 := models.Columna{Nombre: "Col1F4", Orden: 1, TableroID: tablero.ID}
	col2 := models.Columna{Nombre: "Col2F4", Orden: 2, TableroID: tablero.ID}
	if err := tx.Create(&col1).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Create(&col2).Error; err != nil {
		t.Fatal(err)
	}

	// Tablero de otro usuario (colaborador) para columna ajena.
	otroTablero := models.Tablero{Titulo: "Otro tablero Fase4", Plan: models.PlanPrueba, CreadorID: colabCuenta.UsuarioID}
	if err := tx.Create(&otroTablero).Error; err != nil {
		t.Fatal(err)
	}
	otraCol := models.Columna{Nombre: "OtraColF4", Orden: 1, TableroID: otroTablero.ID}
	if err := tx.Create(&otraCol).Error; err != nil {
		t.Fatal(err)
	}

	// Compartir tablero con el colaborador.
	comp := models.TableroCompartido{
		TableroID:        tablero.ID,
		UsuarioID:        colabCuenta.UsuarioID,
		RolEnTablero:     models.RolColaborador,
		EstadoInvitacion: models.InvitacionActiva,
	}
	if err := tx.Create(&comp).Error; err != nil {
		t.Fatal(err)
	}

	// Tarea del dueño en la primera columna.
	tarea := models.Tarea{
		Titulo:    "Tarea Fase4",
		Estado:    models.EstadoPendiente,
		Prioridad: "media",
		ColumnaID: col1.ID,
		CreadorID: duenoCuenta.UsuarioID,
	}
	if err := tx.Create(&tarea).Error; err != nil {
		t.Fatal(err)
	}

	// Router apuntando a la transacción.
	handler := NewRouter(tx, cfg, repository.NewTareaRepository(tx), nil, nil)

	tokenDueno := loginForTest(t, handler, "propietaria@notix.test", "Prop-demo-2026")
	tokenColab := loginForTest(t, handler, "colaborador@notix.test", "Colab-demo-2026")

	// ── 1. GET /tableros → 200 ──────────────────────────────────────────
	resp := performRequest(handler, http.MethodGet, "/tableros", nil, tokenDueno)
	if resp.Code != http.StatusOK {
		t.Errorf("GET /tableros status = %d, want 200: %s", resp.Code, resp.Body.String())
	}

	// ── 2. POST /tableros con {} → 422 ──────────────────────────────────
	resp = performRequest(handler, http.MethodPost, "/tableros", jsonBytes(t, map[string]any{}), tokenDueno)
	if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusBadRequest {
		t.Errorf("POST /tableros {} status = %d, want 400 or 422", resp.Code)
	}

	// ── 3. POST /tableros → 201, prueba_hasta presente ──────────────────
	resp = performRequest(handler, http.MethodPost, "/tableros", jsonBytes(t, map[string]any{"titulo": "Fase4 creado"}), tokenDueno)
	if resp.Code != http.StatusCreated {
		t.Errorf("POST /tableros status = %d, want 201: %s", resp.Code, resp.Body.String())
	}
	var nuevoTablero struct {
		ID          uint       `json:"id"`
		Plan        string     `json:"plan"`
		PruebaHasta *time.Time `json:"prueba_hasta"`
	}
	_ = json.Unmarshal(resp.Body.Bytes(), &nuevoTablero)
	if nuevoTablero.Plan != models.PlanPrueba {
		t.Errorf("plan = %q, want prueba", nuevoTablero.Plan)
	}
	if nuevoTablero.PruebaHasta == nil {
		t.Error("prueba_hasta debería estar presente")
	}

	// ── 4. DELETE /tableros/{id} sobre el recién creado → 204 ───────────
	if nuevoTablero.ID != 0 {
		resp = performRequest(handler, http.MethodDelete, fmt.Sprintf("/tableros/%d", nuevoTablero.ID), nil, tokenDueno)
		if resp.Code != http.StatusNoContent {
			t.Errorf("DELETE /tableros/%d status = %d, want 204: %s", nuevoTablero.ID, resp.Code, resp.Body.String())
		}
	}

	// ── 5. POST /tableros/{id}/columnas con {} → 422 ────────────────────
	resp = performRequest(handler, http.MethodPost, fmt.Sprintf("/tableros/%d/columnas", tablero.ID), jsonBytes(t, map[string]any{}), tokenDueno)
	if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusBadRequest {
		t.Errorf("POST /tableros/%d/columnas {} status = %d", tablero.ID, resp.Code)
	}

	// ── 6. POST /tableros/{id}/columnas → 201 ───────────────────────────
	resp = performRequest(handler, http.MethodPost, fmt.Sprintf("/tableros/%d/columnas", tablero.ID), jsonBytes(t, map[string]any{"nombre": "ColNueva"}), tokenDueno)
	if resp.Code != http.StatusCreated {
		t.Errorf("POST /tableros/%d/columnas status = %d, want 201: %s", tablero.ID, resp.Code, resp.Body.String())
	}
	var colNueva struct {
		ID uint `json:"id"`
	}
	_ = json.Unmarshal(resp.Body.Bytes(), &colNueva)

	// ── 7. PATCH /columnas/{id} con {} → 422 ────────────────────────────
	if colNueva.ID != 0 {
		resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/columnas/%d", colNueva.ID), jsonBytes(t, map[string]any{}), tokenDueno)
		if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusBadRequest {
			t.Errorf("PATCH /columnas/%d {} status = %d", colNueva.ID, resp.Code)
		}
		// ── 8. DELETE /columnas/{id} → 204 ──────────────────────────────
		resp = performRequest(handler, http.MethodDelete, fmt.Sprintf("/columnas/%d", colNueva.ID), nil, tokenDueno)
		if resp.Code != http.StatusNoContent {
			t.Errorf("DELETE /columnas/%d status = %d, want 204: %s", colNueva.ID, resp.Code, resp.Body.String())
		}
	}

	// ── 9. PATCH /tareas/{id} {"estado":"completado"} → 400 ─────────────
	// DisallowUnknownFields rechaza el campo "estado" con 400.
	resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/tareas/%d", tarea.ID),
		jsonBytes(t, map[string]any{"estado": "completado"}), tokenDueno)
	if resp.Code != http.StatusBadRequest {
		t.Errorf("PATCH /tareas/%d {estado} status = %d, want 400", tarea.ID, resp.Code)
	}

	// ── 10. PATCH /tareas/{id} columna de otro tablero → 422 ─────────────
	resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/tareas/%d", tarea.ID),
		jsonBytes(t, map[string]any{"columna_id": otraCol.ID}), tokenDueno)
	if resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("PATCH /tareas/%d columna otro tablero status = %d, want 422", tarea.ID, resp.Code)
	}

	// ── 11. Colaborador no puede cambiar estado por PATCH /tareas/{id} ───
	resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/tareas/%d", tarea.ID),
		jsonBytes(t, map[string]any{"estado": "completado"}), tokenColab)
	if resp.Code != http.StatusBadRequest {
		t.Errorf("colaborador PATCH {estado} status = %d, want 400", resp.Code)
	}

	// ── 12. Colaborador intenta cambiar estado por /tareas/{id}/estado → 403
	resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/tareas/%d/estado", tarea.ID),
		jsonBytes(t, map[string]any{"estado": "en_proceso"}), tokenColab)
	if resp.Code != http.StatusForbidden {
		t.Errorf("colaborador /estado status = %d, want 403: %s", resp.Code, resp.Body.String())
	}

	// ── 13. GET /usuarios/{id} propio → 200, con correo ─────────────────
	resp = performRequest(handler, http.MethodGet, fmt.Sprintf("/usuarios/%d", duenoCuenta.UsuarioID), nil, tokenDueno)
	if resp.Code != http.StatusOK {
		t.Errorf("GET /usuarios/%d (propio) status = %d, want 200", duenoCuenta.UsuarioID, resp.Code)
	}
	var usuarioResp map[string]any
	_ = json.Unmarshal(resp.Body.Bytes(), &usuarioResp)
	if _, ok := usuarioResp["correo"]; !ok {
		t.Error("GET /usuarios/{propio} debería incluir correo")
	}

	// ── 14. GET /tareas/{id}/comentarios → 200 ───────────────────────────
	resp = performRequest(handler, http.MethodGet, fmt.Sprintf("/tareas/%d/comentarios", tarea.ID), nil, tokenDueno)
	if resp.Code != http.StatusOK {
		t.Errorf("GET /tareas/%d/comentarios status = %d, want 200", tarea.ID, resp.Code)
	}

	// ── 15. POST /tareas/{id}/comentarios {} → 422 ───────────────────────
	resp = performRequest(handler, http.MethodPost, fmt.Sprintf("/tareas/%d/comentarios", tarea.ID), jsonBytes(t, map[string]any{}), tokenDueno)
	if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusBadRequest {
		t.Errorf("POST comentarios {} status = %d", resp.Code)
	}

	// ── 16. POST /tareas/{id}/comentarios → 201 ──────────────────────────
	resp = performRequest(handler, http.MethodPost, fmt.Sprintf("/tareas/%d/comentarios", tarea.ID),
		jsonBytes(t, map[string]any{"texto": "comentario de prueba"}), tokenDueno)
	if resp.Code != http.StatusCreated {
		t.Errorf("POST comentarios status = %d, want 201: %s", resp.Code, resp.Body.String())
	}

	// ── 17. POST /tableros/{id}/compartidos {} → 400 ─────────────────────
	resp = performRequest(handler, http.MethodPost, fmt.Sprintf("/tableros/%d/compartidos", tablero.ID),
		jsonBytes(t, map[string]any{}), tokenDueno)
	if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusBadRequest {
		t.Errorf("POST compartidos {} status = %d", resp.Code)
	}

	// ── 18. PATCH /tareas/{id} mover a col2 (mismo tablero) → 200 ────────
	resp = performRequest(handler, http.MethodPatch, fmt.Sprintf("/tareas/%d", tarea.ID),
		jsonBytes(t, map[string]any{"columna_id": col2.ID}), tokenDueno)
	if resp.Code != http.StatusOK {
		t.Errorf("PATCH /tareas/%d mover col2 status = %d, want 200: %s", tarea.ID, resp.Code, resp.Body.String())
	}
	// el estado no cambia
	var tareaResp map[string]any
	_ = json.Unmarshal(resp.Body.Bytes(), &tareaResp)
	if tareaResp["estado"] != models.EstadoPendiente {
		t.Errorf("estado cambió al mover de columna: %v", tareaResp["estado"])
	}

	// ── 19. DELETE /tareas/{id} → 204 ────────────────────────────────────
	resp = performRequest(handler, http.MethodDelete, fmt.Sprintf("/tareas/%d", tarea.ID), nil, tokenDueno)
	if resp.Code != http.StatusNoContent {
		t.Errorf("DELETE /tareas/%d status = %d, want 204: %s", tarea.ID, resp.Code, resp.Body.String())
	}

	_ = time.Now()
}

// jsonBytes marshals a value to JSON for use in test requests.
func jsonBytes(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.TrimSpace(b)
}

// createUserWithRealPassword creates a user with a password we know, for
// integration tests that need a real login.
func createUserWithRealPassword(t *testing.T, tx *gorm.DB, name, email, password, rol string) models.Usuario {
	t.Helper()
	usuario := models.Usuario{Nombre: name, Correo: email, Clave: password}
	if err := tx.Create(&usuario).Error; err != nil {
		t.Fatalf("crear usuario %s: %v", email, err)
	}
	return usuario
}
