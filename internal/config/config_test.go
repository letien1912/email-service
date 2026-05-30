package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadReadsEnvStyleDotEnv(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SMTP_FAILURE_THRESHOLD", "")

	resetForTest(t)
	writeDotEnv(t, strings.Join([]string{
		"APP_ENV=development",
		"SERVER_PORT=8080",
		"DATABASE_URL=postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable",
		"SMTP_FAILURE_THRESHOLD=3",
	}, "\n"))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Env != "development" {
		t.Fatalf("Env = %q, want %q", cfg.Env, "development")
	}

	if cfg.Server.Port != 8080 {
		t.Fatalf("Server.Port = %d, want %d", cfg.Server.Port, 8080)
	}

	if cfg.Database.URL != "postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable" {
		t.Fatalf("Database.URL = %q", cfg.Database.URL)
	}

	if cfg.Email.SMTPFailureThreshold != 3 {
		t.Fatalf("Email.SMTPFailureThreshold = %d, want %d", cfg.Email.SMTPFailureThreshold, 3)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SMTP_FAILURE_THRESHOLD", "")

	resetForTest(t)
	writeDotEnv(t, strings.Join([]string{
		"APP_ENV=development",
		"SERVER_PORT=8080",
		"SMTP_FAILURE_THRESHOLD=3",
	}, "\n"))

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}

	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("Load() error = %q, want DATABASE_URL validation", err.Error())
	}
}

func TestLoadRejectsInvalidServerPort(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SMTP_FAILURE_THRESHOLD", "")

	resetForTest(t)
	writeDotEnv(t, strings.Join([]string{
		"APP_ENV=development",
		"SERVER_PORT=70000",
		"DATABASE_URL=postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable",
		"SMTP_FAILURE_THRESHOLD=3",
	}, "\n"))

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}

	if !strings.Contains(err.Error(), "SERVER_PORT") {
		t.Fatalf("Load() error = %q, want SERVER_PORT validation", err.Error())
	}
}

func TestLoadRejectsInvalidSMTPFailureThreshold(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SMTP_FAILURE_THRESHOLD", "")

	resetForTest(t)
	writeDotEnv(t, strings.Join([]string{
		"APP_ENV=development",
		"SERVER_PORT=8080",
		"DATABASE_URL=postgres://postgres:postgres@localhost:5432/email_service?sslmode=disable",
		"SMTP_FAILURE_THRESHOLD=0",
	}, "\n"))

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}

	if !strings.Contains(err.Error(), "SMTP_FAILURE_THRESHOLD") {
		t.Fatalf("Load() error = %q, want SMTP_FAILURE_THRESHOLD validation", err.Error())
	}
}

func resetForTest(t *testing.T) {
	t.Helper()

	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}

	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("os.Chdir() error = %v", err)
	}

	viper.Reset()
	t.Cleanup(func() {
		viper.Reset()
		_ = os.Chdir(workingDir)
	})
}

func writeDotEnv(t *testing.T, contents string) {
	t.Helper()

	dotEnvPath := filepath.Join(".", ".env")
	if err := os.WriteFile(dotEnvPath, []byte(contents+"\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
}
