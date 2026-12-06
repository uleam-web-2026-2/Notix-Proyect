package database

// TestPermisosNotixAPI verifica que el rol notix_api tenga exactamente los
// permisos que sus repositorios necesitan. La prueba falla si falta cualquier
// INSERT, UPDATE o DELETE que el código ejecuta en producción.
//
// Se ejecuta en CI: el workflow crea el rol notix_api sin permisos y luego
// corre go test ./..., que llega aquí. La prueba aplica las migraciones
// estáticas y comprueba operaciones permitidas y denegadas como notix_api.

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"notix/config"
	"notix/db/migrations"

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

	// Crear las tablas y aplicar los GRANT estáticos de las migraciones.
	if _, err := MigrateAndSeed(duenoDB); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	duenoSQL, err := duenoDB.DB()
	if err != nil {
		t.Fatalf("obtener conexión del dueño: %v", err)
	}
	defer duenoSQL.Close()
	if err := migrations.Run(context.Background(), duenoSQL, os.Getenv("API_DB_USER")); err != nil {
		t.Fatalf("migrations/grants: %v", err)
	}

	// Conexión con el rol de la API: en CI no hay clave separada, así que
	// nos conectamos como el dueño y hacemos SET ROLE para que PostgreSQL
	// aplique los permisos del rol notix_api en esta sesión.
	apiDB, err := sql.Open("pgx", dsnDueno(cfg))
	if err != nil {
		t.Fatalf("abrir conexión API: %v", err)
	}
	defer apiDB.Close()
	apiDB.SetMaxOpenConns(1)
	if _, err := apiDB.Exec(`SET ROLE notix_api`); err != nil {
		t.Fatalf("SET ROLE notix_api: %v — ¿el rol existe y tiene USAGE en el schema?", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("clave-test"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("crear hash de prueba: %v", err)
	}
	hashStr := string(hash)
	correo := fmt.Sprintf("permiso-test-%d@notix.test", time.Now().UnixNano())
	clavePago := fmt.Sprintf("permiso-test-%d", time.Now().UnixNano())
	var usuarioID, tableroID, mensajeID int
	defer func() {
		limpiezas := []struct {
			consulta string
			args     []any
		}{
			{`DELETE FROM comentarios WHERE autor_id = $1 OR tarea_id IN (SELECT id FROM tareas WHERE creador_id = $1)`, []any{usuarioID}},
			{`DELETE FROM tareas WHERE creador_id = $1`, []any{usuarioID}},
			{`DELETE FROM solicitudes_pago WHERE tablero_id IN (SELECT id FROM tableros WHERE creador_id = $1)`, []any{usuarioID}},
			{`DELETE FROM tableros_compartidos WHERE usuario_id = $1 OR tablero_id IN (SELECT id FROM tableros WHERE creador_id = $1)`, []any{usuarioID}},
			{`DELETE FROM columnas WHERE tablero_id IN (SELECT id FROM tableros WHERE creador_id = $1)`, []any{usuarioID}},
			{`DELETE FROM tableros WHERE creador_id = $1`, []any{usuarioID}},
			{`DELETE FROM eventos_embudo WHERE usuario_id = $1`, []any{usuarioID}},
			{`DELETE FROM cuentas WHERE usuario_id = $1`, []any{usuarioID}},
			{`DELETE FROM usuarios WHERE id = $1`, []any{usuarioID}},
			{`DELETE FROM cola.mensajes WHERE id = $1`, []any{mensajeID}},
		}
		for _, limpieza := range limpiezas {
			if _, err := duenoSQL.Exec(limpieza.consulta, limpieza.args...); err != nil {
				t.Errorf("limpiar fixture de permisos: %v", err)
			}
		}
	}()

	leerID := func(db *sql.DB, consulta string, argumentos ...any) (int, error) {
		var id int
		err := db.QueryRow(consulta, argumentos...).Scan(&id)
		return id, err
	}

	ops := []struct {
		nombre string
		fn     func(*sql.DB) error
	}{
		{"INSERT usuarios", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO usuarios (nombre, correo, clave) VALUES ('Test Permisos',$1,'x') RETURNING id`, correo).Scan(&usuarioID)
		}},
		{"INSERT cuentas", func(db *sql.DB) error {
			uid, err := leerID(db, `SELECT id FROM usuarios WHERE correo = $1`, correo)
			if err != nil {
				return err
			}
			if err := db.QueryRow(`INSERT INTO cuentas (usuario_id, correo, clave_hash, rol) VALUES ($1,$2,$3,'propietario') RETURNING id`, uid, correo, hashStr).Scan(new(int)); err != nil {
				return err
			}
			var storedHash string
			return db.QueryRow(`SELECT clave_hash FROM cuentas WHERE correo = $1`, correo).Scan(&storedHash)
		}},
		{"INSERT tableros", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO tableros (titulo, descripcion, creador_id) VALUES ('t','d',$1) RETURNING id`, usuarioID).Scan(&tableroID)
		}},
		{"UPDATE tableros", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE tableros SET titulo = 'actualizado', descripcion = 'actualizado' WHERE id = $1`, tableroID)
			return err
		}},
		{"UPDATE plan del tablero", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE tableros SET plan = 'pro' WHERE id = $1`, tableroID)
			return err
		}},
		{"INSERT columnas", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO columnas (nombre, orden, tablero_id) VALUES ('Col',1,$1) RETURNING id`, tableroID).Scan(new(int))
		}},
		{"UPDATE columnas", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE columnas SET nombre = 'Col2', orden = 2 WHERE tablero_id = $1`, tableroID)
			return err
		}},
		{"INSERT tableros_compartidos", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO tableros_compartidos (tablero_id, usuario_id, rol_en_tablero, estado_invitacion) VALUES ($1,$2,'colaborador','activo') RETURNING id`, tableroID, usuarioID).Scan(new(int))
		}},
		{"INSERT tareas", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO tareas (titulo, contenido, estado, prioridad, columna_id, creador_id) VALUES ('T','','pendiente','media',(SELECT id FROM columnas WHERE tablero_id = $1 LIMIT 1),$2) RETURNING id`, tableroID, usuarioID).Scan(new(int))
		}},
		{"UPDATE tareas", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE tareas SET titulo = 'T2', estado = 'en_proceso' WHERE creador_id = $1`, usuarioID)
			return err
		}},
		{"INSERT comentarios", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO comentarios (texto, tarea_id, autor_id) VALUES ('c',(SELECT id FROM tareas WHERE creador_id = $1 LIMIT 1),$1) RETURNING id`, usuarioID).Scan(new(int))
		}},
		{"INSERT solicitudes_pago", func(db *sql.DB) error {
			_, err := db.Exec(`INSERT INTO solicitudes_pago (tablero_id, clave, monto, estado) VALUES ($1,$2,100,'pendiente')`, tableroID, clavePago)
			return err
		}},
		{"UPDATE solicitudes_pago", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE solicitudes_pago SET estado = 'rechazado' WHERE clave = $1`, clavePago)
			return err
		}},
		{"DELETE solicitudes_pago", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM solicitudes_pago WHERE clave = $1`, clavePago)
			return err
		}},
		{"INSERT eventos_embudo", func(db *sql.DB) error {
			_, err := db.Exec(`INSERT INTO eventos_embudo (usuario_id, origen, llegada_en) VALUES ($1,'permiso_test',now())`, usuarioID)
			return err
		}},
		{"UPDATE eventos_embudo", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE eventos_embudo SET operacion_en = now() WHERE usuario_id = $1`, usuarioID)
			return err
		}},
		{"INSERT cola.mensajes", func(db *sql.DB) error {
			return db.QueryRow(`INSERT INTO cola.mensajes (tema, cuerpo) VALUES ('permiso_test','{}') RETURNING id`).Scan(&mensajeID)
		}},
		{"UPDATE cola.mensajes", func(db *sql.DB) error {
			_, err := db.Exec(`UPDATE cola.mensajes SET procesado_en = now() WHERE id = $1`, mensajeID)
			return err
		}},
		{"DELETE comentarios", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM comentarios WHERE autor_id = $1`, usuarioID)
			return err
		}},
		{"DELETE tableros_compartidos", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM tableros_compartidos WHERE usuario_id = $1`, usuarioID)
			return err
		}},
		{"DELETE tareas", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM tareas WHERE creador_id = $1`, usuarioID)
			return err
		}},
		{"DELETE columnas", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM columnas WHERE tablero_id = $1`, tableroID)
			return err
		}},
		{"DELETE tableros", func(db *sql.DB) error {
			_, err := db.Exec(`DELETE FROM tableros WHERE id = $1`, tableroID)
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

	if _, err := apiDB.Exec(`UPDATE tableros SET creador_id = creador_id WHERE id = $1`, tableroID); err == nil {
		t.Error("notix_api pudo modificar el propietario de un tablero")
	}
	if _, err := apiDB.Exec(`UPDATE columnas SET tablero_id = tablero_id WHERE tablero_id = $1`, tableroID); err == nil {
		t.Error("notix_api pudo reasignar una columna a otro tablero")
	}
	if _, err := duenoSQL.Exec(`DROP TABLE IF EXISTS public.notix_api_permission_probe`); err != nil {
		t.Fatalf("limpiar probe de permisos: %v", err)
	}
	if _, err := apiDB.Exec(`CREATE TABLE public.notix_api_permission_probe (id integer)`); err == nil {
		if _, cleanupErr := duenoSQL.Exec(`DROP TABLE public.notix_api_permission_probe`); cleanupErr != nil {
			t.Errorf("limpiar tabla creada indebidamente: %v", cleanupErr)
		}
		t.Error("notix_api pudo crear una tabla en public")
	}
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
