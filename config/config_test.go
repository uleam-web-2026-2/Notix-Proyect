package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadRequiresDatabasePassword(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DB_PASSWORD must be set") {
		t.Fatalf("Load() error = %v, want DB_PASSWORD required error", err)
	}
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET must contain at least 32 characters") {
		t.Fatalf("Load() error = %v, want JWT_SECRET length error", err)
	}
}

func TestLoadUsesEnvironmentSecrets(t *testing.T) {
	const (
		password = "configured-password"
		secret   = "test-jwt-secret-with-at-least-32-characters"
	)
	t.Setenv("DB_PASSWORD", password)
	t.Setenv("JWT_SECRET", secret)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DBPassword != password {
		t.Errorf("DBPassword = %q, want configured environment value", cfg.DBPassword)
	}
	if string(cfg.JWTSecret) != secret {
		t.Errorf("JWTSecret = %q, want configured environment value", cfg.JWTSecret)
	}
}

func TestLoadUsesAITimeoutBelowRubricLimit(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "")
	t.Setenv("API_DB_USER", "")
	t.Setenv("API_DB_PASSWORD", "")
	t.Setenv("MIGRATION_DB_USER", "")
	t.Setenv("MIGRATION_DB_PASSWORD", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.TiempoIA >= 15*time.Second {
		t.Fatalf("TiempoIA = %s, must be below 15 seconds", cfg.TiempoIA)
	}
	if cfg.TiempoIA != 13*time.Second {
		t.Fatalf("TiempoIA = %s, want 13s after response margin", cfg.TiempoIA)
	}
}

func TestLoadRejectsAITimeoutAboveRubricLimit(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")
	t.Setenv("TIEMPO_ESPERA_SEGUNDOS", "16")
	t.Setenv("API_DB_USER", "")
	t.Setenv("API_DB_PASSWORD", "")
	t.Setenv("MIGRATION_DB_USER", "")
	t.Setenv("MIGRATION_DB_PASSWORD", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "entre 10 y 15") {
		t.Fatalf("Load() error = %v, want timeout range error", err)
	}
}

func TestConfigSelectsSeparateDatabaseCredentials(t *testing.T) {
	t.Setenv("DB_USER", "notix_migrator")
	t.Setenv("DB_PASSWORD", "migration-password")
	t.Setenv("API_DB_USER", "notix_api")
	t.Setenv("API_DB_PASSWORD", "api-password")
	t.Setenv("MIGRATION_DB_USER", "notix_migrator")
	t.Setenv("MIGRATION_DB_PASSWORD", "migration-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	apiCfg, configured := cfg.ForAPI()
	if !configured || apiCfg.DBUser != "notix_api" || apiCfg.DBPassword != "api-password" {
		t.Fatalf("ForAPI() = (%q, configured %v), want restricted credentials", apiCfg.DBUser, configured)
	}
	migrationCfg := cfg.ForMigrations()
	if migrationCfg.DBUser != "notix_migrator" || migrationCfg.DBPassword != "migration-password" {
		t.Fatalf("ForMigrations() = (%q), want migration credentials", migrationCfg.DBUser)
	}
}

func TestConfigFallsBackToDatabaseCredentials(t *testing.T) {
	t.Setenv("DB_USER", "owner")
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("API_DB_USER", "")
	t.Setenv("API_DB_PASSWORD", "")
	t.Setenv("MIGRATION_DB_USER", "")
	t.Setenv("MIGRATION_DB_PASSWORD", "")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	apiCfg, configured := cfg.ForAPI()
	if configured || apiCfg.DBUser != "owner" || apiCfg.DBPassword != "configured-password" {
		t.Fatalf("ForAPI() fallback = (%q, configured %v)", apiCfg.DBUser, configured)
	}
	if migrationCfg := cfg.ForMigrations(); migrationCfg.DBUser != "owner" {
		t.Fatalf("ForMigrations() fallback user = %q, want owner", migrationCfg.DBUser)
	}
}

func TestLoadRequiresDatabaseCredentialPairs(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")
	t.Setenv("API_DB_USER", "notix_api")
	t.Setenv("API_DB_PASSWORD", "")
	t.Setenv("MIGRATION_DB_USER", "")
	t.Setenv("MIGRATION_DB_PASSWORD", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "configurarse juntos") {
		t.Fatalf("Load() error = %v, want API credential-pair error", err)
	}
}

func TestLoadRequiresFixedAPIRole(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret-with-at-least-32-characters")
	t.Setenv("API_DB_USER", "custom_api")
	t.Setenv("API_DB_PASSWORD", "api-password")
	t.Setenv("MIGRATION_DB_USER", "")
	t.Setenv("MIGRATION_DB_PASSWORD", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "debe ser notix_api") {
		t.Fatalf("Load() error = %v, want fixed API role error", err)
	}
}
