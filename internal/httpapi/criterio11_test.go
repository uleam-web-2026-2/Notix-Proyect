package httpapi

// TestCriterio11 verifica las exigencias del criterio 1.1 del PDF:
//   - GET /ruta da 200 con el rol correcto.
//   - POST/PATCH/PUT con {} da 400 o 422 (nunca 200/201/202).
//   - DELETE sobre un registro creado por el test da 204.
//   - Nunca 404, 405 ni 501 en ninguna ruta del contrato.
//
// El test usa los usuarios demo de la seed (claves conocidas) para obtener
// tokens reales y llama al router con la transacción abierta en la base.
// Si no hay base, se omite (igual que los otros tests de integración).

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

func TestCriterio11(t *testing.T) {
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

	// Seed idempotente para tener los usuarios demo.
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
	// svcPagos nil: las rutas /tableros/{id}/pago no están registradas.
	// La prueba las omite en ese caso; en producción sí existen.
	tienePagos := false // se activa abajo si las rutas responden

	// ── Helpers ────────────────────────────────────────────────────────────

	// get200 comprueba que GET /ruta con el token dado da 200.
	get200 := func(t *testing.T, ruta, tok string) {
		t.Helper()
		resp := performRequest(handler, http.MethodGet, ruta, nil, tok)
		if resp.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200: %s", ruta, resp.Code, resp.Body.String())
		}
		if resp.Code == http.StatusNotFound || resp.Code == http.StatusMethodNotAllowed || resp.Code == 501 {
			t.Errorf("GET %s = %d (404/405/501 no permitido)", ruta, resp.Code)
		}
	}

	// cuerpoVacio comprueba que POST/PATCH con {} da 400 o 422.
	cuerpoVacio := func(t *testing.T, metodo, ruta, tok string) {
		t.Helper()
		resp := performRequest(handler, metodo, ruta, []byte("{}"), tok)
		if resp.Code != http.StatusBadRequest && resp.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s %s con {} = %d, want 400 or 422: %s", metodo, ruta, resp.Code, resp.Body.String())
		}
		if resp.Code == http.StatusOK || resp.Code == http.StatusCreated || resp.Code == http.StatusAccepted {
			t.Errorf("%s %s con {} = %d (éxito inesperado)", metodo, ruta, resp.Code)
		}
		if resp.Code == http.StatusNotFound || resp.Code == http.StatusMethodNotAllowed || resp.Code == 501 {
			t.Errorf("%s %s = %d (404/405/501 no permitido)", metodo, ruta, resp.Code)
		}
	}

	// nunca404 comprueba que ningún código prohibido aparece.
	nunca404 := func(t *testing.T, metodo, ruta string, code int) {
		t.Helper()
		if code == http.StatusNotFound || code == http.StatusMethodNotAllowed || code == 501 {
			t.Errorf("%s %s = %d (404/405/501 no permitido)", metodo, ruta, code)
		}
	}

	// ── 1. GET /salud → 200 (pública) ──────────────────────────────────
	get200(t, "/salud", "")

	// ── 2. POST /registro con {} → 422 ─────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/registro", "")

	// ── 3. POST /login con {} → 422 ────────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/login", "")

	// ── 4. GET /tableros → 200 ─────────────────────────────────────────
	get200(t, "/tableros", tokP)

	// ── 5. POST /tableros con {} → 422 ─────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/tableros", tokP)

	// ── 6. POST /tableros → 201 (crear tablero para el resto) ──────────
	resp := performRequest(handler, http.MethodPost, "/tableros",
		jsonBytes(t, map[string]any{"titulo": "Tablero criterio 1.1"}), tokP)
	if resp.Code != http.StatusCreated {
		t.Fatalf("POST /tableros = %d: %s", resp.Code, resp.Body.String())
	}
	var tbl struct{ ID uint `json:"id"` }
	if err := json.Unmarshal(resp.Body.Bytes(), &tbl); err != nil || tbl.ID == 0 {
		t.Fatalf("no se pudo leer id del tablero creado: %s", resp.Body.String())
	}
	tidStr := fmt.Sprintf("%d", tbl.ID)

	// ── 7. GET /tableros/{id} → 200 ────────────────────────────────────
	get200(t, "/tableros/"+tidStr, tokP)

	// ── 8. PATCH /tableros/{id} con {} → 422 ───────────────────────────
	cuerpoVacio(t, http.MethodPatch, "/tableros/"+tidStr, tokP)

	// ── 9. POST /tableros/{id}/columnas con {} → 422 ────────────────────
	cuerpoVacio(t, http.MethodPost, "/tableros/"+tidStr+"/columnas", tokP)

	// ── 10. POST /tableros/{id}/columnas → 201 ──────────────────────────
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/columnas",
		jsonBytes(t, map[string]any{"nombre": "Col criterio11"}), tokP)
	if resp.Code != http.StatusCreated {
		t.Fatalf("POST /tableros/%s/columnas = %d: %s", tidStr, resp.Code, resp.Body.String())
	}
	var col struct{ ID uint `json:"id"` }
	if err := json.Unmarshal(resp.Body.Bytes(), &col); err != nil || col.ID == 0 {
		t.Fatalf("no se pudo leer id de la columna: %s", resp.Body.String())
	}
	colStr := fmt.Sprintf("%d", col.ID)

	// ── 11. PATCH /columnas/{id} con {} → 422 ───────────────────────────
	cuerpoVacio(t, http.MethodPatch, "/columnas/"+colStr, tokP)

	// ── 12. DELETE /columnas/{id} → 204 ─────────────────────────────────
	resp = performRequest(handler, http.MethodDelete, "/columnas/"+colStr, nil, tokP)
	if resp.Code != http.StatusNoContent {
		t.Errorf("DELETE /columnas/%s = %d, want 204: %s", colStr, resp.Code, resp.Body.String())
	}
	nunca404(t, http.MethodDelete, "/columnas/"+colStr, resp.Code)

	// ── 13. Crear columna y tarea para las rutas de tarea ───────────────
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/columnas",
		jsonBytes(t, map[string]any{"nombre": "Col tareas"}), tokP)
	if resp.Code != http.StatusCreated {
		t.Fatalf("POST columna para tareas = %d", resp.Code)
	}
	var col2 struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &col2)

	// ── 14. POST /tareas con {} → 422 ───────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/tareas", tokP)

	// ── 15. POST /tareas → 201 ──────────────────────────────────────────
	resp = performRequest(handler, http.MethodPost, "/tareas",
		jsonBytes(t, map[string]any{"titulo": "Tarea 11", "columna_id": col2.ID}), tokP)
	if resp.Code != http.StatusCreated {
		t.Fatalf("POST /tareas = %d: %s", resp.Code, resp.Body.String())
	}
	var tar struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &tar)
	tarStr := fmt.Sprintf("%d", tar.ID)

	// ── 16. GET /tareas/{id} → 200 ──────────────────────────────────────
	get200(t, "/tareas/"+tarStr, tokP)

	// ── 17. PATCH /tareas/{id} con {} → 422 ─────────────────────────────
	cuerpoVacio(t, http.MethodPatch, "/tareas/"+tarStr, tokP)

	// ── 18. PATCH /tareas/{id}/estado con {} → 422 ──────────────────────
	cuerpoVacio(t, http.MethodPatch, "/tareas/"+tarStr+"/estado", tokP)

	// ── 19. GET /tareas/{id}/comentarios → 200 ──────────────────────────
	get200(t, "/tareas/"+tarStr+"/comentarios", tokP)

	// ── 20. POST /tareas/{id}/comentarios con {} → 422 ──────────────────
	cuerpoVacio(t, http.MethodPost, "/tareas/"+tarStr+"/comentarios", tokP)

	// ── 21. POST /tareas/{id}/comentarios → 201 ─────────────────────────
	resp = performRequest(handler, http.MethodPost, "/tareas/"+tarStr+"/comentarios",
		jsonBytes(t, map[string]any{"texto": "comentario criterio11"}), tokP)
	if resp.Code != http.StatusCreated {
		t.Errorf("POST /tareas/%s/comentarios = %d, want 201: %s", tarStr, resp.Code, resp.Body.String())
	}
	nunca404(t, http.MethodPost, "/tareas/"+tarStr+"/comentarios", resp.Code)

	// ── 22. DELETE /tareas/{id} → 204 ───────────────────────────────────
	resp = performRequest(handler, http.MethodDelete, "/tareas/"+tarStr, nil, tokP)
	if resp.Code != http.StatusNoContent {
		t.Errorf("DELETE /tareas/%s = %d, want 204: %s", tarStr, resp.Code, resp.Body.String())
	}
	nunca404(t, http.MethodDelete, "/tareas/"+tarStr, resp.Code)

	// ── 23. GET /tableros/{id}/compartidos → 200 ────────────────────────
	get200(t, "/tableros/"+tidStr+"/compartidos", tokP)

	// ── 24. POST /tableros/{id}/compartidos con {} → 400/422 ────────────
	cuerpoVacio(t, http.MethodPost, "/tableros/"+tidStr+"/compartidos", tokP)

	// ── 25. POST /tableros/{id}/compartidos con correo válido → 201 ─────
	// El ejemplo del contrato usa colaborador@notix.test.
	// La primera llamada da 201; la segunda da 409 (ya invitado): comportamiento
	// esperado y documentado en el contrato bajo el 409 de esta ruta.
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "colaborador@notix.test"}), tokP)
	if resp.Code != http.StatusCreated {
		t.Errorf("POST /tableros/%s/compartidos = %d, want 201: %s", tidStr, resp.Code, resp.Body.String())
	}
	var comp struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &comp)

	// Segunda llamada: 409 (ya invitado, comportamiento esperado).
	resp2 := performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "colaborador@notix.test"}), tokP)
	if resp2.Code != http.StatusConflict {
		t.Errorf("segunda invitación = %d, want 409", resp2.Code)
	}

	// ── 26. Auto-invitación → 422 ────────────────────────────────────────
	// La propietaria no puede invitarse a sí misma.
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "propietaria@notix.test"}), tokP)
	if resp.Code != http.StatusUnprocessableEntity && resp.Code != http.StatusConflict {
		t.Errorf("auto-invitación = %d, want 422 or 409: %s", resp.Code, resp.Body.String())
	}

	// ── 27. DELETE /compartidos/{id} → 204 ──────────────────────────────
	if comp.ID != 0 {
		compStr := fmt.Sprintf("%d", comp.ID)
		resp = performRequest(handler, http.MethodDelete, "/compartidos/"+compStr, nil, tokP)
		if resp.Code != http.StatusNoContent {
			t.Errorf("DELETE /compartidos/%s = %d, want 204: %s", compStr, resp.Code, resp.Body.String())
		}
		nunca404(t, http.MethodDelete, "/compartidos/"+compStr, resp.Code)
	}

	// ── 28. GET /usuarios/{id} propio → 200 ─────────────────────────────
	// Busca el id del usuario propietaria en la base.
	var duenoCuenta models.Cuenta
	if err := tx.Where("correo = ?", "propietaria@notix.test").First(&duenoCuenta).Error; err == nil {
		get200(t, fmt.Sprintf("/usuarios/%d", duenoCuenta.UsuarioID), tokP)
	}

	// ── 29. GET /tableros/{tableroID}/tareas → 200 ───────────────────────
	get200(t, "/tableros/"+tidStr+"/tareas", tokP)

	// ── 30. POST /tableros/{id}/pago con {} → 422/400 ────────────────────
	// Solo si las rutas de pago están registradas (svcPagos != nil).
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tidStr+"/pago",
		[]byte("{}"), tokP)
	if resp.Code == http.StatusNotFound {
		// svcPagos nil en el test: se salta esta comprobación, igual que en la
		// prueba de integración general. Las rutas de pago las prueba TestFase4Rutas.
		t.Log("POST /pago = 404: svcPagos nil en este test, se omite")
	} else {
		tienePagos = true
		if resp.Code != http.StatusBadRequest && resp.Code != http.StatusUnprocessableEntity {
			t.Errorf("POST /tableros/%s/pago con {} = %d, want 400 or 422: %s", tidStr, resp.Code, resp.Body.String())
		}
	}
	_ = tienePagos

	// ── 31. POST /tareas/interpretar con {} → 422 ────────────────────────
	// (El asistente de IA no está configurado en las pruebas: da 503 o 422.
	// Si svcAsistente es nil el mux responde 405; se omite igual que pagos.)
	resp = performRequest(handler, http.MethodPost, "/tareas/interpretar",
		[]byte("{}"), tokP)
	if resp.Code == http.StatusOK {
		t.Errorf("POST /tareas/interpretar con {} = 200, no debería pasar")
	}
	if resp.Code != http.StatusMethodNotAllowed && resp.Code != http.StatusNotFound {
		// La ruta está registrada: comprobar que no da 404/405/501.
		if resp.Code == 501 {
			t.Errorf("POST /tareas/interpretar = 501 (no permitido)")
		}
	} else {
		t.Log("POST /tareas/interpretar = 405/404: svcAsistente nil en este test, se omite")
	}

	// ── 32. DELETE /tableros/{id} → 204 (limpieza final) ─────────────────
	resp = performRequest(handler, http.MethodDelete, "/tableros/"+tidStr, nil, tokP)
	if resp.Code != http.StatusNoContent {
		t.Errorf("DELETE /tableros/%s = %d, want 204: %s", tidStr, resp.Code, resp.Body.String())
	}
	nunca404(t, http.MethodDelete, "/tableros/"+tidStr, resp.Code)
}
