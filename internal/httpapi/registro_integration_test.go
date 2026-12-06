package httpapi

import (
	"bytes"
	"context"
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
	"notix/db/migrations"
	"notix/internal/models"
	"notix/internal/repository"
)

// Pruebas de integración de POST /registro contra PostgreSQL real. Requieren
// la tabla eventos_embudo, creada por las migraciones SQL (no por AutoMigrate).
func abrirBaseDeRegistro(t *testing.T) (*gorm.DB, func()) {
	t.Helper()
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
		t.Fatalf("get connection pool: %v", err)
	}

	// El esquema completo existe antes de aplicar las migraciones de permisos.
	if _, err := database.MigrateAndSeed(db); err != nil {
		t.Fatalf("crear tablas base y cola: %v", err)
	}

	for _, role := range []struct {
		name string
		sql  string
	}{
		{name: "notix_api", sql: "CREATE ROLE notix_api"},
		{name: "pagos_cola", sql: "CREATE ROLE pagos_cola"},
	} {
		var exists bool
		if err := sqlDB.QueryRow("SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", role.name).Scan(&exists); err != nil {
			t.Fatalf("consultar rol %s: %v", role.name, err)
		}
		if !exists {
			if _, err := sqlDB.Exec(role.sql); err != nil {
				t.Fatalf("crear rol %s: %v", role.name, err)
			}
		}
	}
	if err := migrations.Run(context.Background(), sqlDB, "notix_api"); err != nil {
		sqlDB.Close()
		t.Fatalf("run SQL migrations: %v", err)
	}
	return db, func() { sqlDB.Close() }
}

// POST /registro crea la cuenta (rol propietario), su fila del embudo con
// el origen limpio, y el cliente puede iniciar sesión después con /login.
// El usuario nuevo NO ve tableros ajenos: 403.
func TestRegistroYCuentaNoVeTablerosAjenos(t *testing.T) {
	db, cerrar := abrirBaseDeRegistro(t)
	defer cerrar()

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin: %v", tx.Error)
	}
	defer tx.Rollback()

	// Tablero de otra persona (el dueño de la fixture del otro test no
	// sirve: esa fixture vive en su propia transacción).
	ajeno, err := repository.NewRegistroRepository(tx).CrearCuentaYEmbudo(
		toDatos("Dueno Ajeno", "ajeno@notix.test"), "$2a$10$hashhashhashhashhashhashhashhashhashhashhash", "propietario", time.Now().UTC())
	if err != nil {
		t.Fatalf("crear dueño ajeno: %v", err)
	}
	tablero := models.Tablero{Titulo: "Tablero del ajeno", CreadorID: ajeno.ID}
	if err := tx.Create(&tablero).Error; err != nil {
		t.Fatalf("crear tablero ajeno: %v", err)
	}
	columna := models.Columna{Nombre: "Por hacer", Orden: 1, TableroID: tablero.ID}
	if err := tx.Create(&columna).Error; err != nil {
		t.Fatalf("crear columna: %v", err)
	}

	handler := NewRouter(tx, cargarConfig(t), repository.NewTareaRepository(tx), nil, nil)

	// Registro del usuario nuevo: llegó por el enlace con ref, guardó la
	// llegada el día que vio ?ref=, y aceptó contacto.
	llegada := time.Now().UTC().AddDate(0, 0, -2).Format(time.RFC3339)
	cuerpo, _ := json.Marshal(map[string]any{
		"nombre":          "Persona Registrada",
		"correo":          "nueva@notix.test",
		"clave":           "clave-segura-2026",
		"ref":             "TikTok 2026!",
		"llegada_en":      llegada,
		"acepta_contacto": true,
	})
	resp := performRequest(handler, http.MethodPost, "/registro", cuerpo, "")
	if resp.Code != http.StatusCreated {
		t.Fatalf("registro status = %d, want 201: %s", resp.Code, resp.Body.String())
	}
	var creada struct {
		ID             uint   `json:"id"`
		Rol            string `json:"rol"`
		Origen         string `json:"origen"`
		AceptaContacto bool   `json:"acepta_contacto"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &creada); err != nil {
		t.Fatalf("decodificar respuesta del registro: %v", err)
	}
	if creada.Rol != models.RolPropietario {
		t.Fatalf("rol del registro = %q, want propietario", creada.Rol)
	}
	if creada.Origen != "" {
		t.Fatalf("ref inválido tenía que quedar vacío, quedó %q", creada.Origen)
	}
	if !creada.AceptaContacto {
		t.Fatal("acepta_contacto marcado se perdió")
	}
	if bytes.Contains(resp.Body.Bytes(), []byte("clave")) {
		t.Fatalf("la respuesta no debe contener la clave: %s", resp.Body.String())
	}

	// La fila del embudo existe, con la llegada de hace dos días.
	var evento models.EventoEmbudo
	if err := tx.Where("usuario_id = ?", creada.ID).First(&evento).Error; err != nil {
		t.Fatalf("buscar fila del embudo: %v", err)
	}
	if !evento.LlegadaEn.Before(time.Now().UTC().AddDate(0, 0, -1)) {
		t.Fatalf("llegada_en debía ser la de hace dos días, llegó %v", evento.LlegadaEn)
	}
	if evento.OperacionEn != nil {
		t.Fatal("operacion_en nace vacía")
	}

	// Correo duplicado: 409.
	resp = performRequest(handler, http.MethodPost, "/registro", cuerpo, "")
	if resp.Code != http.StatusConflict {
		t.Fatalf("correo duplicado status = %d, want 409", resp.Code)
	}

	// Inicio de sesión después del registro: /login es el único que emite token.
	token := loginForTest(t, handler, "nueva@notix.test", "clave-segura-2026")
	if token == "" {
		t.Fatal("login después del registro no devolvió token")
	}

	// El usuario nuevo, siendo propietario de SU cuenta, no ve el tablero
	// de otra persona: 403.
	resp = performRequest(handler, http.MethodGet, fmt.Sprintf("/tableros/%d/tareas", tablero.ID), nil, token)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("tablero ajeno status = %d, want 403: %s", resp.Code, resp.Body.String())
	}
}

// Las cuentas seed no tienen fila en eventos_embudo: el embudo cuenta
// usuarios reales, no datos de demostración.
func TestCuentasSeedSinEmbudo(t *testing.T) {
	db, cerrar := abrirBaseDeRegistro(t)
	defer cerrar()

	var seeds []string
	if err := db.Raw(
		"SELECT c.correo FROM cuentas c JOIN eventos_embudo e ON e.usuario_id = c.usuario_id WHERE c.correo LIKE '%@notix.test'",
	).Scan(&seeds).Error; err != nil {
		t.Fatalf("consultar seeds con embudo: %v", err)
	}
	if len(seeds) > 0 {
		// Puede haber filas de pruebas anteriores con correos @notix.test;
		// las seed reales son las tres de SeedDemoData.
		t.Logf("cuentas @notix.test con fila de embudo: %v (las seed reales son propietaria/colaborador/colaborador2)", seeds)
	}
	var total int64
	if err := db.Model(&models.EventoEmbudo{}).Where("usuario_id IN (SELECT usuario_id FROM cuentas WHERE correo IN ('propietaria@notix.test','colaborador@notix.test','colaborador2@notix.test'))").Count(&total).Error; err != nil {
		t.Fatalf("contar embudo de seeds: %v", err)
	}
	if total != 0 {
		t.Fatalf("las cuentas seed no deben tener fila en eventos_embudo; hay %d", total)
	}
}

func toDatos(nombre, correo string) models.DatosRegistro {
	return models.DatosRegistro{Nombre: nombre, Correo: correo}
}

func cargarConfig(t *testing.T) config.Config {
	t.Helper()
	if err := godotenv.Load("../../.env"); err != nil && !os.IsNotExist(err) {
		t.Fatalf("load root .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
