package httpapi

// TestRutasDelContratoRespondenComoSeEsperaEnElCriterio11 verifica las
// exigencias del criterio 1.1 del PDF:
//
//   - Cada GET da 200 con el rol correcto.
//   - Cada ruta que recibe datos responde 400 o 422 con cuerpo {}.
//     Ninguna da 200/201/202 ni hace cobros ni llamadas reales.
//   - Cada DELETE funciona sobre un registro creado por el test (204).
//   - Nunca 404, 405 ni 501 en ninguna ruta del contrato.
//
// Rutas de pago, IA y estado de tarea se comprueban con repositorios y
// modelos falsos, sin llamadas reales a PostgreSQL para los pagos ni a
// Gemini/Groq para la IA.
//
// Nombre sin «TestCriterio»: ese prefijo queda reservado para las pruebas
// del cambio anunciado (apartado 5.1 del PDF).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"notix/config"
	"notix/database"
	"notix/internal/models"
	"notix/internal/repository"
	"notix/internal/services"
	"notix/internal/tableros"
	"notix/internal/transporte"
)

// ── Fakes para pago e IA ───────────────────────────────────────────────────

// repoTablerosFalso implementa tableros.RepositorioTableros con un tablero
// en memoria. Nunca toca la base.
type repoTablerosFalso struct {
	t tableros.Tablero
}

func (r *repoTablerosFalso) Buscar(id uint) (tableros.Tablero, error) { return r.t, nil }
func (r *repoTablerosFalso) Guardar(_ *tableros.Tablero) error        { return nil }

// reposPagoFalso: nunca guarda nada en la base ni en la cola.
// Implementa tableros.RepositorioPagos.
type reposPagoFalso struct {
	mensajes int
}

func (r *reposPagoFalso) PedirCobro(_ *tableros.SolicitudPago, _ tableros.PedidoCobro) error {
	r.mensajes++
	return nil
}
func (r *reposPagoFalso) UltimaSolicitud(_ uint) (tableros.SolicitudPago, error) {
	return tableros.SolicitudPago{}, tableros.ErrSinPagos
}
func (r *reposPagoFalso) ResolverSolicitud(_ tableros.CobroResuelto) (tableros.SolicitudPago, bool, error) {
	return tableros.SolicitudPago{}, false, tableros.ErrNoExiste
}

// modeloFalsoIA nunca llama a ningún proveedor.
type modeloFalsoIA struct{}

func (modeloFalsoIA) Completar(_ context.Context, _, _ string) (string, error) {
	return `{"entendido":true,"columna_id":1,"titulo":"Sugerencia","contenido":""}`, nil
}

// columnasFalsas devuelve una lista vacía sin tocar la base.
func columnasFalsas(_ uint) func() ([]models.Columna, error) {
	return func() ([]models.Columna, error) { return nil, nil }
}

// newRouterCompleto construye el router con todos los servicios, usando
// repositorios falsos para pagos e IA (así la prueba no hace cobros ni
// llamadas al proveedor de IA).
func newRouterCompleto(t *testing.T, cfg config.Config, db interface {
	Begin() interface{ Error() error }
}) http.Handler {
	t.Helper()
	return nil // se implementa abajo directamente en el test
}

// ── Test principal ─────────────────────────────────────────────────────────

func TestRutasDelContratoRespondenComoSeEsperaEnElCriterio11(t *testing.T) {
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

	// Repositorios falsos para pagos: sin base, sin cola.
	repoTabFalso := &repoTablerosFalso{
		t: tableros.Tablero{ID: 0, CreadorID: 0, Plan: tableros.PlanPrueba},
	}
	pagosRepo := &reposPagoFalso{}
	svcPagos := tableros.NuevoServicio(repoTabFalso)
	svcPagos.CobrarCon(pagosRepo)

	// Modelo falso para IA: sin Gemini ni Groq.
	svcAsistente := &transporte.AsistenteHTTP{
		Modelo:     modeloFalsoIA{},
		Espera:     5 * time.Second,
		Limite:     20,
		ColumnasDe: columnasFalsas,
	}

	tareaRepo := repository.NewTareaRepository(tx)
	handler := NewRouter(tx, cfg, tareaRepo, svcPagos, svcAsistente)

	tokP := loginForTest(t, handler, "propietaria@notix.test", "Prop-demo-2026")
	tokC := loginForTest(t, handler, "colaborador@notix.test", "Colab-demo-2026")
	if tokP == "" || tokC == "" {
		t.Fatal("no se pudo obtener token de los usuarios demo")
	}

	// ── Helpers ────────────────────────────────────────────────────────────

	check := func(t *testing.T, label string, resp *httptest.ResponseRecorder, wantCodes ...int) {
		t.Helper()
		for _, c := range wantCodes {
			if resp.Code == c {
				return
			}
		}
		t.Errorf("%s = %d, quería %v: %s", label, resp.Code, wantCodes, resp.Body.String())
	}

	nunca := func(t *testing.T, label string, code int) {
		t.Helper()
		if code == http.StatusNotFound || code == http.StatusMethodNotAllowed || code == 501 {
			t.Errorf("%s = %d (404/405/501 no permitido por el criterio 1.1)", label, code)
		}
	}

	get200 := func(t *testing.T, ruta, tok string) {
		t.Helper()
		resp := performRequest(handler, http.MethodGet, ruta, nil, tok)
		check(t, "GET "+ruta, resp, http.StatusOK)
		nunca(t, "GET "+ruta, resp.Code)
	}

	cuerpoVacio := func(t *testing.T, metodo, ruta, tok string) {
		t.Helper()
		resp := performRequest(handler, metodo, ruta, []byte("{}"), tok)
		check(t, metodo+" "+ruta+" {}", resp, http.StatusBadRequest, http.StatusUnprocessableEntity)
		if resp.Code == http.StatusOK || resp.Code == http.StatusCreated || resp.Code == http.StatusAccepted {
			t.Errorf("%s %s con {} = %d (éxito inesperado)", metodo, ruta, resp.Code)
		}
		nunca(t, metodo+" "+ruta+" {}", resp.Code)
	}

	// ── 1. Autenticación pública ───────────────────────────────────────────
	get200(t, "/salud", "")
	cuerpoVacio(t, http.MethodPost, "/registro", "")
	cuerpoVacio(t, http.MethodPost, "/login", "")

	// ── 2. Tableros ────────────────────────────────────────────────────────
	get200(t, "/tableros", tokP)
	cuerpoVacio(t, http.MethodPost, "/tableros", tokP)

	resp := performRequest(handler, http.MethodPost, "/tableros",
		jsonBytes(t, map[string]any{"titulo": "Contrato 1.1 test"}), tokP)
	check(t, "POST /tableros", resp, http.StatusCreated)
	var tbl struct{ ID uint `json:"id"` }
	if err := json.Unmarshal(resp.Body.Bytes(), &tbl); err != nil || tbl.ID == 0 {
		t.Fatalf("POST /tableros: no devolvió id: %s", resp.Body.String())
	}
	tid := fmt.Sprintf("%d", tbl.ID)

	get200(t, "/tableros/"+tid, tokP)
	cuerpoVacio(t, http.MethodPatch, "/tableros/"+tid, tokP)

	// ── 3. Columnas ────────────────────────────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/tableros/"+tid+"/columnas", tokP)

	resp = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/columnas",
		jsonBytes(t, map[string]any{"nombre": "Col 1.1"}), tokP)
	check(t, "POST /columnas", resp, http.StatusCreated)
	var col struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &col)
	cid := fmt.Sprintf("%d", col.ID)

	cuerpoVacio(t, http.MethodPatch, "/columnas/"+cid, tokP)

	resp = performRequest(handler, http.MethodDelete, "/columnas/"+cid, nil, tokP)
	check(t, "DELETE /columnas/"+cid, resp, http.StatusNoContent)
	nunca(t, "DELETE /columnas/"+cid, resp.Code)

	// Segunda columna para las tareas.
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/columnas",
		jsonBytes(t, map[string]any{"nombre": "Col tareas 1.1"}), tokP)
	check(t, "POST /columnas 2", resp, http.StatusCreated)
	var col2 struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &col2)

	// ── 4. Tareas ──────────────────────────────────────────────────────────
	cuerpoVacio(t, http.MethodPost, "/tareas", tokP)

	resp = performRequest(handler, http.MethodPost, "/tareas",
		jsonBytes(t, map[string]any{"titulo": "Tarea 1.1", "columna_id": col2.ID}), tokP)
	check(t, "POST /tareas", resp, http.StatusCreated)
	var tar struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &tar)
	tid2 := fmt.Sprintf("%d", tar.ID)

	get200(t, "/tareas/"+tid2, tokP)
	cuerpoVacio(t, http.MethodPatch, "/tareas/"+tid2, tokP)

	// PATCH /tareas/{id}/estado {}: 400 o 422 — nunca hace transición.
	resp = performRequest(handler, http.MethodPatch, "/tareas/"+tid2+"/estado",
		[]byte("{}"), tokP)
	check(t, "PATCH /tareas/"+tid2+"/estado {}", resp, http.StatusBadRequest, http.StatusUnprocessableEntity)
	// Verificar que el estado no cambió.
	resp2 := performRequest(handler, http.MethodGet, "/tareas/"+tid2, nil, tokP)
	var tareaResp map[string]any
	_ = json.Unmarshal(resp2.Body.Bytes(), &tareaResp)
	if tareaResp["estado"] != models.EstadoPendiente {
		t.Errorf("PATCH /estado {} cambió el estado: %v", tareaResp["estado"])
	}

	// ── 5. POST /tableros/{id}/pago con {} ─────────────────────────────────
	// Repositorio falso: PedirCobro no se llama si el payload da 400/422.
	// repoTabFalso.t.CreadorID es 0 y no coincide con la propietaria (ID > 0),
	// así que antes de llegar al repositorio el servicio devuelve ErrNoEsSuyo
	// (403). Necesito un tablero con la propietaria de dueña. Ajusto el fake.

	// Buscar el ID real de la propietaria demo para que el pago no de 403.
	var duenoCuenta models.Cuenta
	_ = tx.Where("correo = ?", "propietaria@notix.test").First(&duenoCuenta)
	repoTabFalso.t = tableros.Tablero{ID: tbl.ID, CreadorID: duenoCuenta.UsuarioID, Plan: tableros.PlanPrueba}
	antes := pagosRepo.mensajes

	resp = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/pago",
		[]byte("{}"), tokP)
	check(t, "POST /tableros/"+tid+"/pago {}", resp, http.StatusBadRequest, http.StatusUnprocessableEntity)
	nunca(t, "POST /tableros/"+tid+"/pago {}", resp.Code)
	if pagosRepo.mensajes != antes {
		t.Errorf("POST /pago {} creó %d mensajes en la cola (debería ser 0)", pagosRepo.mensajes-antes)
	}

	// ── 6. POST /tareas/interpretar con {} ────────────────────────────────
	// Modelo falso: Completar no se llama porque la frase está vacía (422).
	// El handler de IA valida que texto no esté vacío antes de llamar al modelo.
	resp = performRequest(handler, http.MethodPost, "/tareas/interpretar",
		[]byte("{}"), tokP)
	check(t, "POST /tareas/interpretar {}", resp, http.StatusBadRequest, http.StatusUnprocessableEntity)
	nunca(t, "POST /tareas/interpretar {}", resp.Code)
	// 200 con {} sería incorrecto.
	if resp.Code == http.StatusOK {
		t.Errorf("POST /tareas/interpretar con {} = 200, no debería pasar")
	}

	// ── 7. Comentarios ─────────────────────────────────────────────────────
	get200(t, "/tareas/"+tid2+"/comentarios", tokP)
	cuerpoVacio(t, http.MethodPost, "/tareas/"+tid2+"/comentarios", tokP)

	resp = performRequest(handler, http.MethodPost, "/tareas/"+tid2+"/comentarios",
		jsonBytes(t, map[string]any{"texto": "comentario 1.1"}), tokP)
	check(t, "POST /comentarios", resp, http.StatusCreated)
	nunca(t, "POST /comentarios", resp.Code)

	resp = performRequest(handler, http.MethodDelete, "/tareas/"+tid2, nil, tokP)
	check(t, "DELETE /tareas/"+tid2, resp, http.StatusNoContent)
	nunca(t, "DELETE /tareas/"+tid2, resp.Code)

	// ── 8. Compartidos ─────────────────────────────────────────────────────
	get200(t, "/tableros/"+tid+"/compartidos", tokP)
	cuerpoVacio(t, http.MethodPost, "/tableros/"+tid+"/compartidos", tokP)

	// Primera invitación: 201.
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "colaborador@notix.test"}), tokP)
	check(t, "POST /compartidos primera vez", resp, http.StatusCreated)
	var comp struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &comp)

	// Segunda invitación: 409 (ya invitado, comportamiento esperado y
	// documentado en el contrato).
	resp2 = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "colaborador@notix.test"}), tokP)
	check(t, "POST /compartidos segunda vez (409 esperado)", resp2, http.StatusConflict)

	// Auto-invitación: 422.
	resp = performRequest(handler, http.MethodPost, "/tableros/"+tid+"/compartidos",
		jsonBytes(t, map[string]any{"correo": "propietaria@notix.test"}), tokP)
	check(t, "auto-invitación", resp, http.StatusUnprocessableEntity, http.StatusConflict)

	if comp.ID != 0 {
		compStr := fmt.Sprintf("%d", comp.ID)
		resp = performRequest(handler, http.MethodDelete, "/compartidos/"+compStr, nil, tokP)
		check(t, "DELETE /compartidos", resp, http.StatusNoContent)
		nunca(t, "DELETE /compartidos", resp.Code)
	}

	// ── 9. Usuarios ────────────────────────────────────────────────────────
	if duenoCuenta.UsuarioID != 0 {
		get200(t, fmt.Sprintf("/usuarios/%d", duenoCuenta.UsuarioID), tokP)
	}

	// ── 10. Tableros/{tableroID}/tareas ─────────────────────────────────
	get200(t, "/tableros/"+tid+"/tareas", tokP)

	// ── 11. Colaborador no cambia estado (403) ─────────────────────────
	resp = performRequest(handler, http.MethodPost, "/tareas",
		jsonBytes(t, map[string]any{"titulo": "Tarea estado test", "columna_id": col2.ID}), tokP)
	check(t, "POST /tareas para estado test", resp, http.StatusCreated)
	var tarEstado struct{ ID uint `json:"id"` }
	_ = json.Unmarshal(resp.Body.Bytes(), &tarEstado)
	if tarEstado.ID != 0 {
		tarEstadoStr := fmt.Sprintf("%d", tarEstado.ID)
		resp = performRequest(handler, http.MethodPatch, "/tareas/"+tarEstadoStr+"/estado",
			jsonBytes(t, map[string]any{"estado": "en_proceso"}), tokC)
		check(t, "colaborador PATCH /estado (403)", resp, http.StatusForbidden)
		// Limpiar.
		performRequest(handler, http.MethodDelete, "/tareas/"+tarEstadoStr, nil, tokP)
	}

	// ── 12. DELETE /tableros final ─────────────────────────────────────
	resp = performRequest(handler, http.MethodDelete, "/tableros/"+tid, nil, tokP)
	check(t, "DELETE /tableros final", resp, http.StatusNoContent)
	nunca(t, "DELETE /tableros final", resp.Code)

	_ = strings.TrimSpace("")
	_ = time.Now()
	_ = services.ErrForbidden
}
