package config

import (
	"os"
	"testing"
	"time"
)

// allEnvKeys — все переменные окружения, которые читает Load().
var allEnvKeys = []string{
	"LEADHELPER_ADDR", "LEADHELPER_DSN", "LEADHELPER_LOG_LEVEL", "LEADHELPER_LOG_FILE",
	"LEADHELPER_JWT_SECRET", "LEADHELPER_TOKEN_TTL", "LEADHELPER_REMEMBER_TTL",
	"JIRA_HOST", "JIRA_EMAIL", "JIRA_API_TOKEN", "JIRA_PROJECT_KEY",
	"JIRA_RETRY_COUNT", "JIRA_RETRY_DELAY_MS", "JIRA_TIMEOUT", "JIRA_CONNECT_TIMEOUT",
}

func TestLoadDefaults(t *testing.T) {
	for _, key := range allEnvKeys {
		t.Setenv(key, "")
	}
	cfg := Load()
	if cfg.Server.Addr != ":8080" {
		t.Errorf("Server.Addr = %q, ожидалось :8080", cfg.Server.Addr)
	}
	if cfg.Database.DSN != "" {
		t.Errorf("Database.DSN = %q, ожидалось пустая строка", cfg.Database.DSN)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("Logging.Level = %q, ожидалось info", cfg.Logging.Level)
	}
	if cfg.Logging.File != "./leadhelper.log" {
		t.Errorf("Logging.File = %q, ожидалось ./leadhelper.log", cfg.Logging.File)
	}
	if cfg.Jira.Timeout != 30*time.Second {
		t.Errorf("Jira.Timeout = %v, ожидалось 30s", cfg.Jira.Timeout)
	}
	if cfg.Jira.ConnectTimeout != 10*time.Second {
		t.Errorf("Jira.ConnectTimeout = %v, ожидалось 10s", cfg.Jira.ConnectTimeout)
	}
	if cfg.Auth.JWTSecret != "change-me-in-production" {
		t.Errorf("Auth.JWTSecret = %q", cfg.Auth.JWTSecret)
	}
	if cfg.Auth.TokenTTL != 24*time.Hour {
		t.Errorf("Auth.TokenTTL = %v, ожидалось 24h", cfg.Auth.TokenTTL)
	}
	if cfg.Auth.RememberTTL != 720*time.Hour {
		t.Errorf("Auth.RememberTTL = %v, ожидалось 720h", cfg.Auth.RememberTTL)
	}
	if cfg.Jira.RetryCount != 3 {
		t.Errorf("Jira.RetryCount = %d, ожидалось 3", cfg.Jira.RetryCount)
	}
	if cfg.Jira.RetryDelay != 2*time.Second {
		t.Errorf("Jira.RetryDelay = %v, ожидалось 2s", cfg.Jira.RetryDelay)
	}
	if cfg.Jira.Host != "" || cfg.Jira.Email != "" || cfg.Jira.APIToken != "" || cfg.Jira.Project != "" {
		t.Error("Jira-настройки должны быть пустыми по умолчанию")
	}
}

// TestLoadFromEnv проверяет чтение всех настроек из переменных окружения.
func TestLoadFromEnv(t *testing.T) {
	t.Setenv("LEADHELPER_ADDR", "127.0.0.1:9090")
	t.Setenv("LEADHELPER_JWT_SECRET", "s3cret")
	t.Setenv("LEADHELPER_TOKEN_TTL", "2h")
	t.Setenv("LEADHELPER_REMEMBER_TTL", "96h")
	t.Setenv("JIRA_HOST", "https://jira.example.com")
	t.Setenv("JIRA_EMAIL", "dev@example.com")
	t.Setenv("JIRA_API_TOKEN", "token")
	t.Setenv("JIRA_PROJECT_KEY", "DIP")
	t.Setenv("JIRA_RETRY_COUNT", "5")
	t.Setenv("JIRA_RETRY_DELAY_MS", "100")

	cfg := Load()
	if cfg.Server.Addr != "127.0.0.1:9090" {
		t.Errorf("Server.Addr = %q", cfg.Server.Addr)
	}
	if cfg.Auth.JWTSecret != "s3cret" {
		t.Errorf("Auth.JWTSecret = %q", cfg.Auth.JWTSecret)
	}
	if cfg.Auth.TokenTTL != 2*time.Hour {
		t.Errorf("Auth.TokenTTL = %v", cfg.Auth.TokenTTL)
	}
	if cfg.Auth.RememberTTL != 96*time.Hour {
		t.Errorf("Auth.RememberTTL = %v", cfg.Auth.RememberTTL)
	}
	if cfg.Jira.Host != "https://jira.example.com" {
		t.Errorf("Jira.Host = %q", cfg.Jira.Host)
	}
	if cfg.Jira.Email != "dev@example.com" {
		t.Errorf("Jira.Email = %q", cfg.Jira.Email)
	}
	if cfg.Jira.APIToken != "token" {
		t.Errorf("Jira.APIToken = %q", cfg.Jira.APIToken)
	}
	if cfg.Jira.Project != "DIP" {
		t.Errorf("Jira.Project = %q", cfg.Jira.Project)
	}
	if cfg.Jira.RetryCount != 5 {
		t.Errorf("Jira.RetryCount = %d", cfg.Jira.RetryCount)
	}
	if cfg.Jira.RetryDelay != 100*time.Millisecond {
		t.Errorf("Jira.RetryDelay = %v", cfg.Jira.RetryDelay)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	t.Setenv("JIRA_RETRY_COUNT", "abc")
	t.Setenv("JIRA_RETRY_DELAY_MS", "xyz")
	t.Setenv("LEADHELPER_TOKEN_TTL", "not-a-duration")

	cfg := Load()
	if cfg.Jira.RetryCount != 3 {
		t.Errorf("Jira.RetryCount = %d, ожидалось 3 при некорректном значении", cfg.Jira.RetryCount)
	}
	if cfg.Jira.RetryDelay != 2*time.Second {
		t.Errorf("Jira.RetryDelay = %v, ожидалось 2s при некорректном значении", cfg.Jira.RetryDelay)
	}
	if cfg.Auth.TokenTTL != 24*time.Hour {
		t.Errorf("Auth.TokenTTL = %v, ожидалось 24h при некорректном значении", cfg.Auth.TokenTTL)
	}
}

func TestLoadFromJSONFiles(t *testing.T) {
	t.Setenv("LEADHELPER_CONFIG_DIR", t.TempDir())
	// Файлы создаются тестом во временном каталоге.
	writeJSON(t, "server.json", `{"addr": "127.0.0.1:7070"}`)
	writeJSON(t, "database.json", `{"dsn": "postgres://test:test@127.0.0.1:5432/test?sslmode=disable"}`)
	writeJSON(t, "logging.json", `{"level": "debug", "file": "/tmp/log.txt"}`)
	writeJSON(t, "auth.json", `{"jwt_secret": "json-secret", "token_ttl": "3h", "remember_ttl": "96h"}`)
	writeJSON(t, "jira.json", `{"host": "https://jira.local", "email": "a@b.c", "api_token": "tok", "project": "PROJ", "retry_count": 7, "retry_delay": "5s", "timeout": "15s", "connect_timeout": "3s"}`)

	cfg := Load()
	if cfg.Server.Addr != "127.0.0.1:7070" {
		t.Errorf("Server.Addr = %q, ожидалось 127.0.0.1:7070", cfg.Server.Addr)
	}
	if cfg.Database.DSN == "" {
		t.Error("Database.DSN должен быть прочитан из database.json")
	}
	if cfg.Logging.Level != "debug" || cfg.Logging.File != "/tmp/log.txt" {
		t.Errorf("Logging = %+v, ожидалось debug + /tmp/log.txt", cfg.Logging)
	}
	if cfg.Auth.JWTSecret != "json-secret" || cfg.Auth.TokenTTL != 3*time.Hour || cfg.Auth.RememberTTL != 96*time.Hour {
		t.Errorf("Auth = %+v, ожидалось json-secret/3h/96h", cfg.Auth)
	}
	if cfg.Jira.Host != "https://jira.local" || cfg.Jira.RetryCount != 7 || cfg.Jira.Timeout != 15*time.Second {
		t.Errorf("Jira = %+v, ожидалось jira.local/7/15s", cfg.Jira)
	}
}

func TestLoadEnvOverridesJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LEADHELPER_CONFIG_DIR", dir)
	writeJSON(t, "server.json", `{"addr": "127.0.0.1:7070"}`)
	t.Setenv("LEADHELPER_ADDR", "127.0.0.1:8080")

	cfg := Load()
	if cfg.Server.Addr != "127.0.0.1:8080" {
		t.Errorf("Server.Addr = %q, ожидалось переопределение из env", cfg.Server.Addr)
	}
}

func writeJSON(t *testing.T, name, content string) {
	t.Helper()
	dir := os.Getenv("LEADHELPER_CONFIG_DIR")
	if dir == "" {
		t.Fatal("LEADHELPER_CONFIG_DIR пуст")
	}
	if err := writeFile(dir, name, content); err != nil {
		t.Fatalf("запись %s: %v", name, err)
	}
}

func writeFile(dir, name, content string) error {
	return os.WriteFile(dir+"/"+name, []byte(content), 0o644)
}
