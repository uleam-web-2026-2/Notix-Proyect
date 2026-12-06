package migrations

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"notix/config"
	"notix/database"
)

// abrirBase conecta a la base de las pruebas de integración (o salta si no
// hay ninguna disponible). Devuelve el pool y el GORM, para poder crear las
// tablas base si la base está vacía.
func abrirBase(t *testing.T) (*sql.DB, *gorm.DB) {
	t.Helper()
	if err := godotenv.Load("../../.env"); err != nil && !os.IsNotExist(err) {
		t.Fatalf("load root .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	g, err := database.Connect(cfg)
	if err != nil {
		if os.Getenv("RUN_DB_INTEGRATION") == "true" {
			t.Fatalf("PostgreSQL integration database is required: %v", err)
		}
		t.Skipf("PostgreSQL is unavailable; start the database to run this integration test: %v", err)
	}
	sqlDB, err := g.DB()
	if err != nil {
		t.Fatalf("get connection pool: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return sqlDB, g
}

// La guarda: si la conexión es el rol de la API, Run se niega antes
// de tocar nada.
func TestRunRechazaElRolDeLaAPI(t *testing.T) {
	db, _ := abrirBase(t)
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("SET ROLE notix_api"); err != nil {
		t.Fatalf("asumir rol de API en la base de integración: %v", err)
	}
	defer db.Exec("RESET ROLE")

	err := Run(context.Background(), db, "notix_api")
	if err == nil {
		t.Fatal("Run con el rol de la API tenía que negarse")
	}
	if !strings.Contains(err.Error(), "rol de la API") {
		t.Fatalf("el error debía nombrar la guarda del rol de la API: %v", err)
	}
}

// Correr Run dos veces seguidas: la segunda no aplica nada nuevo. La tabla
// migraciones queda con los archivos que ya existían y no crece.
func TestRunDosVecesNoAplicaNadaNuevo(t *testing.T) {
	db, g := abrirBase(t)
	if _, err := database.MigrateAndSeed(g); err != nil {
		t.Fatalf("crear tablas base y cola: %v", err)
	}
	var antes int
	if err := db.QueryRow("SELECT count(*) FROM migraciones").Scan(&antes); err != nil {
		// la primera vez puede no existir: Run la crea
		antes = -1
	}
	ctx := context.Background()
	apiUser := os.Getenv("API_DB_USER")
	if apiUser == "" {
		apiUser = "notix_api"
	}
	if err := Run(ctx, db, apiUser); err != nil {
		t.Fatalf("primera corrida: %v", err)
	}
	if err := Run(ctx, db, apiUser); err != nil {
		t.Fatalf("segunda corrida: %v", err)
	}
	var despues int
	if err := db.QueryRow("SELECT count(*) FROM migraciones").Scan(&despues); err != nil {
		t.Fatal(err)
	}
	if despues < 4 {
		t.Fatalf("archivos aplicados: %d, se esperaban al menos 0001 a 0004", despues)
	}
	if antes >= 0 && despues != antes {
		t.Fatalf("la segunda corrida aplicó algo nuevo: antes %d, después %d", antes, despues)
	}
}

func TestRolAPIFijo(t *testing.T) {
	rol, err := rolAPI("")
	if err != nil || rol != `"notix_api"` {
		t.Fatalf("rolAPI(\"\") = (%q, %v), want fixed role", rol, err)
	}
	if _, err := rolAPI("custom_role"); err == nil {
		t.Fatal("rolAPI aceptó un identificador de rol no documentado")
	}
}
