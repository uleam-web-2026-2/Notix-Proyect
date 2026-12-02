package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"notix/config"
	"notix/database"
	"notix/internal/models"
	"notix/internal/repository"
)

// TestGetColumnas comprueba GET /tableros/{id}/columnas:
//   - 200 con columnas ordenadas para propietario o colaborador activo
//   - 403 para usuario sin acceso
func TestGetColumnas(t *testing.T) {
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
		t.Skipf("PostgreSQL is unavailable: %v", err)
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

	// Tablero demo (id=1) tiene columnas seed. Propietaria → 200.
	resp := performRequest(handler, http.MethodGet, "/tableros/1/columnas", nil, tokP)
	if resp.Code != http.StatusOK {
		t.Fatalf("propietaria GET /tableros/1/columnas = %d: %s", resp.Code, resp.Body.String())
	}
	var cols []models.Columna
	if err := json.Unmarshal(resp.Body.Bytes(), &cols); err != nil {
		t.Fatalf("decodificar columnas: %v", err)
	}
	if len(cols) == 0 {
		t.Fatal("se esperaban columnas en el tablero demo")
	}
	for i := 1; i < len(cols); i++ {
		if cols[i].Orden < cols[i-1].Orden {
			t.Errorf("columnas no ordenadas: %d antes de %d", cols[i-1].Orden, cols[i].Orden)
		}
	}
	t.Logf("propietaria: %d columnas, primera=%q ✓", len(cols), cols[0].Nombre)

	// Colaborador activo en el tablero demo → 200.
	resp = performRequest(handler, http.MethodGet, "/tableros/1/columnas", nil, tokC)
	if resp.Code != http.StatusOK {
		t.Errorf("colaborador GET /tableros/1/columnas = %d, want 200", resp.Code)
	}

	// Tablero de otro usuario → 403. Uso el tablero de la propietaria demo
	// pero con el token de un usuario sin acceso (creamos uno nuevo).
	regResp := performRequest(handler, http.MethodPost, "/registro",
		jsonBytes(t, map[string]any{"nombre": "Ajeno", "correo": "ajeno-col@notix.test", "clave": "clave-segura-2026"}), "")
	if regResp.Code != http.StatusCreated {
		t.Fatalf("registro ajeno = %d", regResp.Code)
	}
	tokAjeno := loginForTest(t, handler, "ajeno-col@notix.test", "clave-segura-2026")
	resp = performRequest(handler, http.MethodGet, "/tableros/1/columnas", nil, tokAjeno)
	if resp.Code != http.StatusForbidden {
		t.Errorf("ajeno GET /tableros/1/columnas = %d, want 403", resp.Code)
	}
}
