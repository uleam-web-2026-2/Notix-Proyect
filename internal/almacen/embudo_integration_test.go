package almacen

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"notix/config"
	"notix/database"
	"notix/db/migrations"
	"notix/internal/models"
)

// Prueba de integración: MarcarOperacion escribe operacion_en UNA sola vez.
// La garantía es el WHERE operacion_en IS NULL; se comprueba viendo que el
// momento de la primera marca no cambia con mensajes repetidos (cada UPDATE
// corre en su propia conexión, así now() difiere entre llamadas).
func TestMarcarOperacionUnaSolaVez(t *testing.T) {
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
	defer sqlDB.Close()

	asegurarEmbudo(t, db, sqlDB)

	usuario := models.Usuario{Nombre: "Embudo Prueba", Correo: fmt.Sprintf("embudo-prueba-%d@notix.test", time.Now().UnixNano()), Clave: "hash"}
	if err := db.Create(&usuario).Error; err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	defer db.Where("usuario_id = ?", usuario.ID).Delete(&models.EventoEmbudo{})
	defer db.Delete(&models.Usuario{}, usuario.ID)

	llegada := time.Now().UTC().AddDate(0, 0, -1)
	evento := models.EventoEmbudo{UsuarioID: usuario.ID, Origen: "tiktok", LlegadaEn: llegada, RegistradoEn: time.Now().UTC()}
	if err := db.Create(&evento).Error; err != nil {
		t.Fatalf("crear evento: %v", err)
	}

	embudo := &Embudo{DB: db}
	if err := embudo.MarcarOperacion(usuario.ID); err != nil {
		t.Fatalf("marcar operación: %v", err)
	}
	var primera models.EventoEmbudo
	if err := db.Where("usuario_id = ?", usuario.ID).First(&primera).Error; err != nil {
		t.Fatal(err)
	}
	if primera.OperacionEn == nil {
		t.Fatal("operacion_en debía quedar escrita")
	}

	// La cola repite: el mismo mensaje puede llegar varias veces. El WHERE
	// operacion_en IS NULL hace que la marca NO se reescriba: el momento de
	// la primera queda.
	time.Sleep(20 * time.Millisecond)
	for range 3 {
		if err := embudo.MarcarOperacion(usuario.ID); err != nil {
			t.Fatalf("marcar operación repetida: %v", err)
		}
	}
	var reescrito models.EventoEmbudo
	if err := db.Where("usuario_id = ?", usuario.ID).First(&reescrito).Error; err != nil {
		t.Fatal(err)
	}
	if !reescrito.OperacionEn.Equal(*primera.OperacionEn) {
		t.Fatalf("operacion_en se reescribió: primero %v, después %v", primera.OperacionEn, reescrito.OperacionEn)
	}

	// Un usuario sin fila (cuenta seed): no es error, no toca nada.
	if err := embudo.MarcarOperacion(999999); err != nil {
		t.Fatalf("usuario sin fila no es error: %v", err)
	}
}

// asegurarEmbudo crea la tabla eventos_embudo con las migraciones SQL si
// todavía no existe (idempotente).
func asegurarEmbudo(t *testing.T, g *gorm.DB, sqlDB *sql.DB) {
	t.Helper()
	if _, err := database.MigrateAndSeed(g); err != nil {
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
		t.Fatalf("run SQL migrations: %v", err)
	}
}
