package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	JWTSecret   []byte
	TokenExpiry time.Duration
	TiempoIA    time.Duration
	LimiteIA    int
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

	// Hito 3 · IA. El servidor corta peticiones a los 5 s (ReadHeaderTimeout).
	// El modelo tiene un segundo menos para responder, así la API alcanza a
	// devolver el 503 antes de que el servidor corte la conexión.
	tiempoEspera := 5 * time.Second
	if v := os.Getenv("TIEMPO_ESPERA_SEGUNDOS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 2 {
			return Config{}, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero de 2 o más, llegó %q", v)
		}
		tiempoEspera = time.Duration(n) * time.Second
	}
	tiempoIA := tiempoEspera - time.Second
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

	return Config{
		Port:           port,
		DBHost:         envOrDefault("DB_HOST", "localhost"),
		DBPort:         envOrDefault("DB_PORT", "5434"),
		DBUser:         envOrDefault("DB_USER", "notix"),
		DBPassword:     dbPassword,
		DBName:         envOrDefault("DB_NAME", "notix"),
		DBSSLMode:      envOrDefault("DB_SSLMODE", "disable"),
		JWTSecret:      []byte(secret),
		TokenExpiry:    tokenExpiry,
		TiempoIA:       tiempoIA,
		LimiteIA:       limiteIA,
		RegistroLimite: limiteRegistro,
		InvitarLimite:  limiteInvitar,
		CORSOrigen:     envOrDefault("CORS_ORIGEN", "http://localhost:5173"),
		WSOrigenDemo:   os.Getenv("WS_ORIGEN_DEMO"),
	}, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
