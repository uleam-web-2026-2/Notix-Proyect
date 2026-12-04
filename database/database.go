package database

import (
	"fmt"
	"net"
	"net/url"
	"regexp"

	"notix/config"
	"notix/internal/models"
	"notix/internal/tableros"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DemoData struct {
	BoardID         uint
	OwnerColumnID   uint
	ForbiddenTaskID uint
}

func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Path:   cfg.DBName,
	}
	query := dsn.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	query.Set("TimeZone", "UTC")
	dsn.RawQuery = query.Encode()

	db, err := gorm.Open(postgres.Open(dsn.String()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL at %s:%s: %w", cfg.DBHost, cfg.DBPort, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get PostgreSQL connection pool: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping PostgreSQL at %s:%s: %w", cfg.DBHost, cfg.DBPort, err)
	}
	return db, nil
}

// laCola crea la tabla de pendientes en su propio esquema.
// pagos_cola solo tiene permiso sobre esta tabla; no puede leer tableros ni solicitudes.
var laCola = []string{
	"CREATE SCHEMA IF NOT EXISTS cola",
	`CREATE TABLE IF NOT EXISTS cola.mensajes (
		id           bigserial PRIMARY KEY,
		tema         text NOT NULL,
		cuerpo       jsonb NOT NULL,
		creado_en    timestamptz NOT NULL DEFAULT now(),
		procesado_en timestamptz
	)`,
	"CREATE INDEX IF NOT EXISTS mensajes_pendientes ON cola.mensajes (tema, id) WHERE procesado_en IS NULL",
}

func MigrateAndSeed(db *gorm.DB) (DemoData, error) {
	if err := db.AutoMigrate(
		&models.Usuario{},
		&models.Tablero{},
		&models.Columna{},
		&models.Tarea{},
		&models.TableroCompartido{},
		&models.Comentario{},
		&models.Cuenta{},
		&tableros.SolicitudPago{}, // hito 3
	); err != nil {
		return DemoData{}, fmt.Errorf("migrate database tables: %w", err)
	}
	// Hito 3: crea el esquema cola y su tabla de mensajes.
	for _, orden := range laCola {
		if err := db.Exec(orden).Error; err != nil {
			return DemoData{}, fmt.Errorf("create queue schema: %w", err)
		}
	}
	demo, err := SeedDemoData(db)
	if err != nil {
		return DemoData{}, fmt.Errorf("seed demo data: %w", err)
	}
	return demo, nil
}

var validRoleName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// GrantAPIPrivileges gives the runtime role only the reads and task writes
// used by the repositories. Migrations and demo seeding run as another role.
func GrantAPIPrivileges(db *gorm.DB, apiUser string) error {
	if !validRoleName.MatchString(apiUser) {
		return fmt.Errorf("invalid API database role name %q", apiUser)
	}
	role := `"` + apiUser + `"`
	statements := []string{
		`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC`,
		`REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM PUBLIC`,
		`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM ` + role,
		`REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM ` + role,
		`REVOKE CREATE ON SCHEMA public FROM ` + role,
		`GRANT USAGE ON SCHEMA public TO ` + role,
		// Lectura de todas las tablas que la API consulta.
		`GRANT SELECT ON TABLE cuentas, usuarios, tableros, tableros_compartidos, columnas, tareas, comentarios TO ` + role,
		// Hito 3: el registro (POST /registro) crea usuarios y cuentas.
		`GRANT INSERT ON TABLE cuentas, usuarios TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE cuentas_id_seq, usuarios_id_seq TO ` + role,
		// Tableros: CREATE, UPDATE título/descripción, DELETE (con cascada).
		`GRANT INSERT, UPDATE, DELETE ON TABLE tableros TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE tableros_id_seq TO ` + role,
		// Columnas: CREATE, UPDATE, DELETE (con cascada al borrar tablero).
		`GRANT INSERT, UPDATE, DELETE ON TABLE columnas TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE columnas_id_seq TO ` + role,
		// Compartidos: invitar (INSERT) y revocar (DELETE).
		`GRANT INSERT, DELETE ON TABLE tableros_compartidos TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE tableros_compartidos_id_seq TO ` + role,
		// Comentarios: crear (INSERT) y borrar en cascada con la tarea (DELETE).
		`GRANT INSERT, DELETE ON TABLE comentarios TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE comentarios_id_seq TO ` + role,
		// Tareas: crear, editar y borrar (DELETE al borrar columna/tablero).
		`GRANT INSERT, UPDATE, DELETE ON TABLE tareas TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE tareas_id_seq TO ` + role,
		// Hito 3: solicitudes de pago y cola.
		`GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE solicitudes_pago TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE solicitudes_pago_id_seq TO ` + role,
		`GRANT USAGE ON SCHEMA cola TO ` + role,
		`GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO ` + role,
		// Hito 3: actualizar el plan del tablero cuando el pago se aprueba
		// (ya incluido en UPDATE de tableros arriba).
		// Hito 3: el embudo (POST /registro y el pago con cupón).
		`GRANT SELECT, INSERT, UPDATE ON TABLE eventos_embudo TO ` + role,
		`GRANT USAGE ON SEQUENCE eventos_embudo_id_seq TO ` + role,
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("grant API database privileges: %w", err)
		}
	}
	return nil
}

// GrantColPrivileges da al usuario de la cola (pagos_cola) solo los permisos
// necesarios sobre cola.mensajes. No puede leer tableros ni solicitudes.
func GrantColPrivileges(db *gorm.DB, colUser string) error {
	if !validRoleName.MatchString(colUser) {
		return fmt.Errorf("invalid queue database role name %q", colUser)
	}
	role := `"` + colUser + `"`
	statements := []string{
		`GRANT USAGE ON SCHEMA cola TO ` + role,
		`GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO ` + role,
		`GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO ` + role,
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("grant queue database privileges: %w", err)
		}
	}
	return nil
}

func SeedDemoData(db *gorm.DB) (DemoData, error) {
	var demo DemoData
	err := db.Transaction(func(tx *gorm.DB) error {
		owner, err := seedUserAndAccount(tx, "Propietaria Demo", "propietaria@notix.test", "Prop-demo-2026", models.RolPropietario)
		if err != nil {
			return err
		}
		collaborator, err := seedUserAndAccount(tx, "Colaborador Demo", "colaborador@notix.test", "Colab-demo-2026", models.RolColaborador)
		if err != nil {
			return err
		}
		secondCollaboratorPassword := "colab2-notix"
		secondCollaborator, err := seedUserAndAccount(tx, "Segundo Colaborador Demo", "colaborador2@notix.test", secondCollaboratorPassword, models.RolColaborador)
		if err != nil {
			return err
		}
		secondCollaboratorHash, err := bcrypt.GenerateFromPassword([]byte(secondCollaboratorPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash demo password for %s: %w", secondCollaborator.Correo, err)
		}
		if err := tx.Model(&models.Cuenta{}).Where("correo = ?", secondCollaborator.Correo).Update("clave_hash", string(secondCollaboratorHash)).Error; err != nil {
			return fmt.Errorf("update demo password for %s: %w", secondCollaborator.Correo, err)
		}

		board := models.Tablero{Titulo: "Notix - tablero de demostración", CreadorID: owner.ID}
		if err := tx.Where("creador_id = ? AND titulo = ?", owner.ID, board.Titulo).FirstOrCreate(&board).Error; err != nil {
			return fmt.Errorf("create demo board: %w", err)
		}
		demo.BoardID = board.ID

		var columns []models.Columna
		for i, name := range []string{"Por hacer", "En proceso", "Completado"} {
			column := models.Columna{Nombre: name, Orden: i + 1, TableroID: board.ID}
			if err := tx.Where("tablero_id = ? AND orden = ?", board.ID, i+1).FirstOrCreate(&column).Error; err != nil {
				return fmt.Errorf("create demo column %q: %w", name, err)
			}
			columns = append(columns, column)
		}
		demo.OwnerColumnID = columns[0].ID

		for _, member := range []models.Usuario{collaborator, secondCollaborator} {
			share := models.TableroCompartido{
				TableroID:        board.ID,
				UsuarioID:        member.ID,
				RolEnTablero:     models.RolColaborador,
				EstadoInvitacion: models.InvitacionActiva,
			}
			if err := tx.Where("tablero_id = ? AND usuario_id = ?", board.ID, member.ID).Assign(
				models.TableroCompartido{RolEnTablero: models.RolColaborador, EstadoInvitacion: models.InvitacionActiva},
			).FirstOrCreate(&share).Error; err != nil {
				return fmt.Errorf("share demo board with collaborator %d: %w", member.ID, err)
			}
		}

		forbiddenTask := models.Tarea{
			Titulo:    "DEMO: transición prohibida",
			Contenido: "Debe permanecer en pendiente durante toda la demostración.",
			Estado:    models.EstadoPendiente,
			ColumnaID: columns[0].ID,
			CreadorID: owner.ID,
		}
		if err := tx.Where("columna_id = ? AND titulo = ?", columns[0].ID, forbiddenTask.Titulo).FirstOrCreate(&forbiddenTask).Error; err != nil {
			return fmt.Errorf("create forbidden-transition demo task: %w", err)
		}
		demo.ForbiddenTaskID = forbiddenTask.ID
		return nil
	})
	return demo, err
}

func seedUserAndAccount(tx *gorm.DB, name, email, password, role string) (models.Usuario, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.Usuario{}, fmt.Errorf("hash demo password for %s: %w", email, err)
	}
	user := models.Usuario{Nombre: name, Correo: email, Clave: string(hash)}
	if err := tx.Where("correo = ?", email).FirstOrCreate(&user).Error; err != nil {
		return models.Usuario{}, fmt.Errorf("create demo user %s: %w", email, err)
	}

	account := models.Cuenta{
		UsuarioID: user.ID,
		Correo:    email,
		ClaveHash: string(hash),
		Rol:       role,
	}
	if err := tx.Where("correo = ?", email).FirstOrCreate(&account).Error; err != nil {
		return models.Usuario{}, fmt.Errorf("create demo account %s: %w", email, err)
	}
	return user, nil
}
