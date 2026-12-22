// Package config загружает настройки приложения из JSON-файлов в каталоге
// config/ (server.json, database.json, logging.json, auth.json, jira.json).
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Config хранит все настройки приложения.
type Config struct {
	// Server — настройки HTTP-сервера.
	Server ServerConfig
	// Database — подключение к PostgreSQL.
	Database DatabaseConfig
	// Logging — настройка логирования.
	Logging LoggingConfig
	// Auth — аутентификация: секрет JWT и TTL токенов.
	Auth AuthConfig
	// Jira — подключение к Jira (хост, токены, ретраи, таймауты).
	Jira JiraConfig
}

// ServerConfig — настройки HTTP-сервера.
type ServerConfig struct {
	// Addr — адрес, на котором слушает HTTP-сервер.
	Addr string `json:"addr"`
}

// DatabaseConfig — подключение к базе данных.
type DatabaseConfig struct {
	// DSN — строка подключения к внешнему PostgreSQL.
	DSN string `json:"dsn"`
}

// LoggingConfig — настройка логирования.
type LoggingConfig struct {
	// Level — уровень логирования(debug/info/warn/error).
	Level string `json:"level"`
	// File — путь к файлу логов; пустая строка — только консоль.
	File string `json:"file"`
}

// AuthConfig — аутентификация и срок жизни токенов.
type AuthConfig struct {
	// JWTSecret — секрет подписи JWT-токенов.
	JWTSecret string
	// TokenTTL — время жизни обычного токена аутентификации.
	TokenTTL time.Duration
	// RememberTTL — время жизни токена «запомнить меня».
	RememberTTL time.Duration
}

// JiraConfig — подключение к Jira.
type JiraConfig struct {
	// Host — базовый URL сервера Jira.
	Host string
	// Email — учётная запись для аутентификации.
	Email string
	// APIToken — API-токен Jira.
	APIToken string
	// Project — ключ проекта Jira по умолчанию.
	Project string
	// RetryCount — число повторных попыток при сбое (0 — без повторов).
	RetryCount int
	// RetryDelay — пауза между повторными попытками.
	RetryDelay time.Duration
	// Timeout — полный таймаут запроса к Jira.
	Timeout time.Duration
	// ConnectTimeout — таймаут установки соединения.
	ConnectTimeout time.Duration
}

type rawAuthConfig struct {
	JWTSecret   string `json:"jwt_secret"`
	TokenTTL    string `json:"token_ttl"`
	RememberTTL string `json:"remember_ttl"`
}

type rawJiraConfig struct {
	Host           string `json:"host"`
	Email          string `json:"email"`
	APIToken       string `json:"api_token"`
	Project        string `json:"project"`
	RetryCount     *int   `json:"retry_count"`
	RetryDelay     string `json:"retry_delay"`
	Timeout        string `json:"timeout"`
	ConnectTimeout string `json:"connect_timeout"`
}

// Load собирает конфигурацию.
func Load() Config {
	cfg := Config{
		Server:   ServerConfig{Addr: ":8080"},
		Database: DatabaseConfig{DSN: ""},
		Logging:  LoggingConfig{Level: "info", File: "./leadhelper.log"},
		Auth:     AuthConfig{JWTSecret: "change-me-in-production", TokenTTL: 24 * time.Hour, RememberTTL: 720 * time.Hour},
		Jira:     JiraConfig{RetryCount: 3, RetryDelay: 2 * time.Second, Timeout: 30 * time.Second, ConnectTimeout: 10 * time.Second},
	}

	dir := env("LEADHELPER_CONFIG_DIR", "config")
	applyJSON(filepath.Join(dir, "server.json"), &cfg.Server)
	applyJSON(filepath.Join(dir, "database.json"), &cfg.Database)
	applyJSON(filepath.Join(dir, "logging.json"), &cfg.Logging)

	var rawAuth rawAuthConfig
	if applyJSON(filepath.Join(dir, "auth.json"), &rawAuth) {
		if rawAuth.JWTSecret != "" {
			cfg.Auth.JWTSecret = rawAuth.JWTSecret
		}
		if d, err := time.ParseDuration(rawAuth.TokenTTL); err == nil {
			cfg.Auth.TokenTTL = d
		}
		if d, err := time.ParseDuration(rawAuth.RememberTTL); err == nil {
			cfg.Auth.RememberTTL = d
		}
	}

	var rawJira rawJiraConfig
	if applyJSON(filepath.Join(dir, "jira.json"), &rawJira) {
		if rawJira.Host != "" {
			cfg.Jira.Host = rawJira.Host
		}
		if rawJira.Email != "" {
			cfg.Jira.Email = rawJira.Email
		}
		if rawJira.APIToken != "" {
			cfg.Jira.APIToken = rawJira.APIToken
		}
		if rawJira.Project != "" {
			cfg.Jira.Project = rawJira.Project
		}
		if rawJira.RetryCount != nil {
			cfg.Jira.RetryCount = *rawJira.RetryCount
		}
		if d, err := time.ParseDuration(rawJira.RetryDelay); err == nil {
			cfg.Jira.RetryDelay = d
		}
		if d, err := time.ParseDuration(rawJira.Timeout); err == nil {
			cfg.Jira.Timeout = d
		}
		if d, err := time.ParseDuration(rawJira.ConnectTimeout); err == nil {
			cfg.Jira.ConnectTimeout = d
		}
	}

	applyEnvOverrides(&cfg)
	return cfg
}

// applyJSON читает JSON-файл в структуру; отсутствующий файл — не ошибка
// (используются дефолты или предыдущие значения).
func applyJSON(path string, target any) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if err := json.Unmarshal(b, target); err != nil {
		return false
	}
	return true
}

// applyEnvOverrides переопределяет настройки из переменных окружения
// (совместимость с прежним env-only конфигом): LEADHELPER_ADDR, LEADHELPER_DSN,
// LEADHELPER_LOG_LEVEL, LEADHELPER_LOG_FILE, LEADHELPER_JWT_SECRET,
// LEADHELPER_TOKEN_TTL, LEADHELPER_REMEMBER_TTL, JIRA_HOST, JIRA_EMAIL,
// JIRA_API_TOKEN, JIRA_PROJECT_KEY, JIRA_RETRY_COUNT, JIRA_RETRY_DELAY_MS,
// JIRA_TIMEOUT, JIRA_CONNECT_TIMEOUT.
func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("LEADHELPER_ADDR"); v != "" {
		cfg.Server.Addr = v
	}
	if v := os.Getenv("LEADHELPER_DSN"); v != "" {
		cfg.Database.DSN = v
	}
	if v := os.Getenv("LEADHELPER_LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv("LEADHELPER_LOG_FILE"); v != "" {
		cfg.Logging.File = v
	}
	if v := os.Getenv("LEADHELPER_JWT_SECRET"); v != "" {
		cfg.Auth.JWTSecret = v
	}
	if v := os.Getenv("LEADHELPER_TOKEN_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Auth.TokenTTL = d
		}
	}
	if v := os.Getenv("LEADHELPER_REMEMBER_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Auth.RememberTTL = d
		}
	}
	if v := os.Getenv("JIRA_HOST"); v != "" {
		cfg.Jira.Host = v
	}
	if v := os.Getenv("JIRA_EMAIL"); v != "" {
		cfg.Jira.Email = v
	}
	if v := os.Getenv("JIRA_API_TOKEN"); v != "" {
		cfg.Jira.APIToken = v
	}
	if v := os.Getenv("JIRA_PROJECT_KEY"); v != "" {
		cfg.Jira.Project = v
	}
	if v := os.Getenv("JIRA_RETRY_COUNT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Jira.RetryCount = n
		}
	}
	if v := os.Getenv("JIRA_RETRY_DELAY_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Jira.RetryDelay = time.Duration(n) * time.Millisecond
		}
	}
	if v := os.Getenv("JIRA_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Jira.Timeout = d
		}
	}
	if v := os.Getenv("JIRA_CONNECT_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Jira.ConnectTimeout = d
		}
	}
}

// env возвращает значение переменной окружения или значение по умолчанию.
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
