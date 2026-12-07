package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	DBHost              string
	DBPort              string
	DBUser              string
	DBPassword          string
	APIDBUser           string
	APIDBPassword       string
	MigrationDBUser     string
	MigrationDBPassword string
	DBName              string
	DBSSLMode           string
	JWTSecret           []byte
	TokenExpiry         time.Duration
	TiempoIA            time.Duration
	LimiteIA            int
	// Hito 3: límite de registros por minuto y por IP (compartir IP es común
	// en redes de universidad o de operador móvil; se puede subir el día de
	// la demostración sin tocar código).
	RegistroLimite int
	// Hito 3: invitaciones por minuto y por usuario autenticado.
	InvitarLimite int
	CORSOrigen    string // origen permitido para CORS; nunca *
	WSOrigenDemo  string // origen extra para WebSocket en demo MCP (vacío = ninguno)
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	tokenExpiry, err := time.ParseDuration(envOrDefault("TOKEN_TTL", "8h"))
	if err != nil || tokenExpiry <= 0 {
		return Config{}, fmt.Errorf("TOKEN_TTL must be a positive Go duration")
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD must be set")
	}

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}

	port := envOrDefault("PORT", "8080")
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("PORT must be an integer from 1 to 65535")
	}

	// El límite total de la rúbrica es menor de 15 s. Se reservan 2 s
	// para serializar y devolver la respuesta.
	tiempoEspera := 15 * time.Second
	if v := os.Getenv("TIEMPO_ESPERA_SEGUNDOS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 10 || n > 15 {
			return Config{}, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero entre 10 y 15, llegó %q", v)
		}
		tiempoEspera = time.Duration(n) * time.Second
	}
	tiempoIA := tiempoEspera - 2*time.Second // 2 s de margen para serializar la respuesta
	if tiempoIA < time.Second {
		tiempoIA = time.Second
	}

	limiteIA := 10
	if v := os.Getenv("LIMITE_IA_POR_HORA"); v != "" {
		if limiteIA, err = strconv.Atoi(v); err != nil || limiteIA < 1 || limiteIA > 20 {
			return Config{}, fmt.Errorf("LIMITE_IA_POR_HORA debe ser un entero de 1 a 20, llegó %q", v)
		}
	}

	// Hito 3: límite de registros por minuto y por IP. Cinco por defecto;
	// se puede subir para la demostración (redes compartidas).
	limiteRegistro := 5
	if v := os.Getenv("LIMITE_REGISTRO_POR_MINUTO"); v != "" {
		if limiteRegistro, err = strconv.Atoi(v); err != nil || limiteRegistro < 1 || limiteRegistro > 1000 {
			return Config{}, fmt.Errorf("LIMITE_REGISTRO_POR_MINUTO debe ser un entero de 1 a 1000, llegó %q", v)
		}
	}

	// Hito 3: invitaciones por minuto y por usuario autenticado (no por
	// IP: el dueño invita a varias personas seguidas en la demostración).
	limiteInvitar := 30
	if v := os.Getenv("LIMITE_INVITAR_POR_MINUTO"); v != "" {
		if limiteInvitar, err = strconv.Atoi(v); err != nil || limiteInvitar < 1 || limiteInvitar > 1000 {
			return Config{}, fmt.Errorf("LIMITE_INVITAR_POR_MINUTO debe ser un entero de 1 a 1000, llegó %q", v)
		}
	}

	apiDBUser := os.Getenv("API_DB_USER")
	apiDBPassword := os.Getenv("API_DB_PASSWORD")
	if (apiDBUser == "") != (apiDBPassword == "") {
		return Config{}, fmt.Errorf("API_DB_USER y API_DB_PASSWORD deben configurarse juntos")
	}
	if apiDBUser != "" && apiDBUser != "notix_api" {
		return Config{}, fmt.Errorf("API_DB_USER debe ser notix_api")
	}

	migrationDBUser := os.Getenv("MIGRATION_DB_USER")
	migrationDBPassword := os.Getenv("MIGRATION_DB_PASSWORD")
	if (migrationDBUser == "") != (migrationDBPassword == "") {
		return Config{}, fmt.Errorf("MIGRATION_DB_USER y MIGRATION_DB_PASSWORD deben configurarse juntos")
	}

	return Config{
		Port:                port,
		DBHost:              envOrDefault("DB_HOST", "localhost"),
		DBPort:              envOrDefault("DB_PORT", "5434"),
		DBUser:              envOrDefault("DB_USER", "notix"),
		DBPassword:          dbPassword,
		APIDBUser:           apiDBUser,
		APIDBPassword:       apiDBPassword,
		MigrationDBUser:     migrationDBUser,
		MigrationDBPassword: migrationDBPassword,
		DBName:              envOrDefault("DB_NAME", "notix"),
		DBSSLMode:           envOrDefault("DB_SSLMODE", "disable"),
		JWTSecret:           []byte(secret),
		TokenExpiry:         tokenExpiry,
		TiempoIA:            tiempoIA,
		LimiteIA:            limiteIA,
		RegistroLimite:      limiteRegistro,
		InvitarLimite:       limiteInvitar,
		CORSOrigen:          strings.TrimRight(envOrDefault("CORS_ORIGEN", "http://localhost:5173"), "/"),
		WSOrigenDemo:        strings.TrimRight(os.Getenv("WS_ORIGEN_DEMO"), "/"),
	}, nil
}

// ForAPI usa el rol restringido cuando está configurado; conserva el
// usuario DB_* como fallback para los entornos existentes.
func (c Config) ForAPI() (Config, bool) {
	if c.APIDBUser == "" {
		return c, false
	}
	c.DBUser = c.APIDBUser
	c.DBPassword = c.APIDBPassword
	return c, true
}

// ForMigrations usa las credenciales de migración cuando están configuradas.
func (c Config) ForMigrations() Config {
	if c.MigrationDBUser != "" {
		c.DBUser = c.MigrationDBUser
		c.DBPassword = c.MigrationDBPassword
	}
	return c
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
