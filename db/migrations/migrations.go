// Package migrations ejecuta los archivos SQL de esta carpeta, en orden por
// nombre, una sola vez cada uno. La tabla «migraciones» guarda los nombres de
// los archivos ya aplicados: correr migrate otra vez no repite nada.
//
// Reglas del paquete (Hito 3):
//   - Los archivos se nombran NNNN_descripcion.sql y no se renomran ni se
//     editan después de aplicarse; un cambio nuevo es un archivo nuevo.
//   - Cada archivo es idempotente (IF NOT EXISTS / IF EXISTS) para que correr
//     sobre una base ya migrada no falle.
//   - Cada archivo corre dentro de UNA transacción: si una sentencia falla,
//     se aborta todo el archivo y el error nombra al culpable.
//   - Los archivos no llevan funciones con «;» dentro del cuerpo: las
//     sentencias se separan por «;».
//   - Solo corre con el usuario dueño de las tablas (el de MIGRATION_DB_USER),
//     nunca con el rol de la API: Run lo comprueba antes de empezar.
//   - Los GRANT de cada tabla nueva van dentro de su propio SQL.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

//go:embed *.sql
var archivos embed.FS

// Run aplica todos los archivos pendientes. apiUser es el rol con el que corre
// la API en tiempo de ejecución (notix_api): si la conexión actual es ese rol,
// se rechaza, porque las migraciones exigen el dueño.
func Run(ctx context.Context, db *sql.DB, apiUser string) error {
	if apiUser != "" {
		var actual string
		if err := db.QueryRowContext(ctx, "SELECT current_user").Scan(&actual); err != nil {
			return fmt.Errorf("migrations: leer current_user: %w", err)
		}
		if actual == apiUser {
			return fmt.Errorf("migrations: no se ejecutan con el rol de la API (%s); use el usuario dueño de las tablas", apiUser)
		}
	}

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS migraciones (
		nombre      text PRIMARY KEY,
		aplicada_en timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("migrations: crear tabla migraciones: %w", err)
	}

	nombres, err := fs.Glob(archivos, "*.sql")
	if err != nil {
		return fmt.Errorf("migrations: listar archivos: %w", err)
	}
	sort.Strings(nombres)

	rol, err := rolAPI(apiUser)
	if err != nil {
		return err
	}

	for _, nombre := range nombres {
		aplicada, err := yaAplicada(ctx, db, nombre)
		if err != nil {
			return err
		}
		if aplicada {
			continue
		}
		contenido, err := archivos.ReadFile(nombre)
		if err != nil {
			return fmt.Errorf("migrations: leer %s: %w", nombre, err)
		}
		if err := aplicar(ctx, db, nombre, sustituirRol(string(contenido), rol)); err != nil {
			return err
		}
	}
	return nil
}

func yaAplicada(ctx context.Context, db *sql.DB, nombre string) (bool, error) {
	var uno int
	err := db.QueryRowContext(ctx, "SELECT 1 FROM migraciones WHERE nombre = $1", nombre).Scan(&uno)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migrations: consultar migraciones: %w", err)
	}
	return true, nil
}

// aplicar corre un archivo dentro de una transacción. Si algo falla, se
// deshace el archivo completo y el error lleva el nombre del culpable.
func aplicar(ctx context.Context, db *sql.DB, nombre, contenido string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrations %s: abrir transacción: %w", nombre, err)
	}
	defer tx.Rollback()

	for _, sentencia := range separar(contenido) {
		if _, err := tx.ExecContext(ctx, sentencia); err != nil {
			return fmt.Errorf("migrations %s: %w", nombre, err)
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO migraciones (nombre) VALUES ($1)", nombre); err != nil {
		return fmt.Errorf("migrations %s: registrar en migraciones: %w", nombre, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrations %s: confirmar: %w", nombre, err)
	}
	return nil
}

// rolAPI: el rol con el que corre la API en tiempo de ejecución. Los
// archivos SQL lo nombran como {{ROL_API}}; Run lo sustituye por el rol
// real antes de ejecutar, así el mismo SQL sirve en cualquier despliegue.
// Se devuelve como identificador SQL entre comillas, y solo se aceptan
// letras, números y guion bajo: nada de pegar el valor crudo en el SQL.
func rolAPI(apiUser string) (string, error) {
	if apiUser == "" {
		return `"notix_api"`, nil
	}
	if !nombreDeRolValido.MatchString(apiUser) {
		return "", fmt.Errorf("migrations: el nombre del rol de la API (%q) solo puede llevar letras, números y guion bajo", apiUser)
	}
	return `"` + apiUser + `"`, nil
}

// nombreDeRolValido: primera letra o guion bajo, luego letras, números y
// guion bajo. Igual que el patrón de GrantAPIPrivileges.
var nombreDeRolValido = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// sustituirRol reemplaza el marcador {{ROL_API}} de los archivos SQL por el
// rol real de la API.
func sustituirRol(contenido, rol string) string {
	return strings.ReplaceAll(contenido, "{{ROL_API}}", rol)
}

// separar quita los comentarios de línea (--) y parte el archivo en
// sentencias por «;». Los archivos de este paquete no llevan cuerpos con «;».
func separar(contenido string) []string {
	var lineas []string
	for _, linea := range strings.Split(contenido, "\n") {
		if corte := strings.Index(linea, "--"); corte >= 0 {
			linea = linea[:corte]
		}
		lineas = append(lineas, linea)
	}
	var sentencias []string
	for _, s := range strings.Split(strings.Join(lineas, "\n"), ";") {
		if strings.TrimSpace(s) != "" {
			sentencias = append(sentencias, s)
		}
	}
	return sentencias
}
