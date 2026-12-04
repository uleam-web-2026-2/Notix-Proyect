package database

// TestPermisosNotixAPI verifica que el rol notix_api tenga exactamente los
// permisos que sus repositorios necesitan. La prueba falla si falta cualquier
// INSERT, UPDATE o DELETE que el código ejecuta en producción.
//
// Se ejecuta en CI: el workflow crea el rol notix_api sin permisos y luego
// corre go test ./..., que llega aquí. La prueba aplica GrantAPIPrivileges
// (como hace migrate) y comprueba cada operación con una conexión al rol.

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"

	"notix/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestPermisosNotixAPI(t *testing.T) {
	if os.Getenv("RUN_DB_INTEGRATION") != "true" {
		t.Skip("requiere RUN_DB_INTEGRATION=true y PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	// Conexión con el usuario dueño (el que corre en CI: postgres).
	duenoDB, err := gorm.Open(postgres.Open(dsnDueno(cfg)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("conectar como dueño: %v", err)
	}

	// Aplicar migrate + grants (idempotente).
	if _, err := MigrateAndSeed(duenoDB); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	apiUser := "notix_api"
	if u := os.Getenv("API_DB_USER"); u != "" {
		apiUser = u
	}
	if err := GrantAPIPrivileges(duenoDB, apiUser); err != nil {
		t.Fatalf("grant: %v", err)
	}

	// Conexión con el rol de la API: en CI no hay clave separada, así que
	// nos conectamos como el dueño y hacemos SET ROLE para que PostgreSQL
	// aplique los permisos del rol notix_api en esta sesión.
	apiDB, err := sql.Open("pgx", dsnDueno(cfg))
	if err != nil {
		t.Fatalf("abrir conexión API: %v", err)
	}
	defer apiDB.Close()
	if _, err := apiDB.Exec(`SET ROLE "` + apiUser + `"`); err != nil {
		t.Fatalf("SET ROLE %s: %v — ¿el rol existe y tiene USAGE en el schema?", apiUser, err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("clave-test"), bcrypt.MinCost)
	hashStr := string(hash)
	correo := fmt.Sprintf("permiso-test-%d@notix.test", os.Getpid())

	ops := []struct {
		nombre string
		fn     func(*sql.DB) error
	}{
		{"INSERT usuarios", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO usuarios (nombre, correo, clave) VALUES ('Test Permisos','`+correo+`','x') RETURNING id`).Scan(new(int))
		}},
		{"INSERT cuentas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			return db.QueryRow(`INSERT INTO cuentas (usuario_id, correo, clave_hash, rol) VALUES ($1,$2,$3,'propietario') RETURNING id`, uid, correo, hashStr).Scan(new(int))
		}},
		{"INSERT tableros", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			return db.QueryRow(`INSERT INTO tableros (titulo, descripcion, creador_id) VALUES ('t','d',$1) RETURNING id`, uid).Scan(new(int))
		}},
		{"UPDATE tableros", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`UPDATE tableros SET titulo = 'actualizado' WHERE creador_id = $1`, uid)
			return err
		}},
		{"INSERT columnas", func(db *sql.DB) error {
			var bid int
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			db.QueryRow(`SELECT id FROM tableros WHERE creador_id = $1 LIMIT 1`, uid).Scan(&bid)
			return db.QueryRow(`INSERT INTO columnas (nombre, orden, tablero_id) VALUES ('Col',1,$1) RETURNING id`, bid).Scan(new(int))
		}},
		{"UPDATE columnas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			var bid int
			db.QueryRow(`SELECT id FROM tableros WHERE creador_id = $1 LIMIT 1`, uid).Scan(&bid)
			_, err := db.Exec(`UPDATE columnas SET nombre = 'Col2' WHERE tablero_id = $1`, bid)
			return err
		}},
		{"INSERT tableros_compartidos", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			var bid int
			db.QueryRow(`SELECT id FROM tableros WHERE creador_id = $1 LIMIT 1`, uid).Scan(&bid)
			return db.QueryRow(`INSERT INTO tableros_compartidos (tablero_id, usuario_id, rol_en_tablero, estado_invitacion) VALUES ($1,$2,'colaborador','activo') RETURNING id`, bid, uid).Scan(new(int))
		}},
		{"INSERT tareas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			var cid int
			db.QueryRow(`SELECT id FROM columnas WHERE tablero_id = (SELECT id FROM tableros WHERE creador_id = $1 LIMIT 1) LIMIT 1`, uid).Scan(&cid)
			return db.QueryRow(`INSERT INTO tareas (titulo, estado, prioridad, columna_id, creador_id) VALUES ('T','pendiente','media',$1,$2) RETURNING id`, cid, uid).Scan(new(int))
		}},
		{"UPDATE tareas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`UPDATE tareas SET titulo = 'T2' WHERE creador_id = $1`, uid)
			return err
		}},
		{"INSERT comentarios", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			var tid int
			db.QueryRow(`SELECT id FROM tareas WHERE creador_id = $1 LIMIT 1`, uid).Scan(&tid)
			return db.QueryRow(`INSERT INTO comentarios (texto, tarea_id, autor_id) VALUES ('c',$1,$2) RETURNING id`, tid, uid).Scan(new(int))
		}},
		{"DELETE comentarios", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`DELETE FROM comentarios WHERE autor_id = $1`, uid)
			return err
		}},
		{"DELETE tableros_compartidos", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`DELETE FROM tableros_compartidos WHERE usuario_id = $1`, uid)
			return err
		}},
		{"DELETE tareas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`DELETE FROM tareas WHERE creador_id = $1`, uid)
			return err
		}},
		{"DELETE columnas", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`DELETE FROM columnas WHERE tablero_id = (SELECT id FROM tableros WHERE creador_id = $1 LIMIT 1)`, uid)
			return err
		}},
		{"DELETE tableros", func(db *sql.DB) error {
			var uid int
			db.QueryRow(`SELECT id FROM usuarios WHERE correo = $1`, correo).Scan(&uid)
			_, err := db.Exec(`DELETE FROM tableros WHERE creador_id = $1`, uid)
			return err
		}},
	}

	for _, op := range ops {
		t.Run(op.nombre, func(t *testing.T) {
			if err := op.fn(apiDB); err != nil {
				t.Errorf("%s falló — falta permiso: %v", op.nombre, err)
			}
		})
	}

	// Limpiar.
	duenoDB.Exec(`DELETE FROM usuarios WHERE correo = ?`, correo)
}

func dsnDueno(cfg config.Config) string {
	u := url.URL{
		Scheme:   "postgres",
		Host:     cfg.DBHost + ":" + cfg.DBPort,
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Path:     cfg.DBName,
		RawQuery: "sslmode=" + cfg.DBSSLMode + "&TimeZone=UTC",
	}
	return u.String()
}
