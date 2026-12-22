// Package di собирает зависимости приложения через google/wire
package di

import (
	"io/fs"
	"leadhelper/internal/repository"

	"leadhelper/internal/config"
	"leadhelper/internal/jira"
	"leadhelper/internal/service"
	"leadhelper/internal/static"
)

// NewAuthServiceFromConfig создаёт сервис аутентификации из конфигурации
func NewAuthServiceFromConfig(cfg config.Config, users repository.UserRepository) *service.AuthService {
	return service.NewAuthService(users, cfg.Auth.JWTSecret, cfg.Auth.TokenTTL, cfg.Auth.RememberTTL)
}

// NewJiraClientFromConfig создаёт Jira-клиент из конфигурации приложения.
func NewJiraClientFromConfig(cfg config.Config) *jira.Client {
	return jira.NewClient(jira.Config{
		Host:           cfg.Jira.Host,
		Email:          cfg.Jira.Email,
		APIToken:       cfg.Jira.APIToken,
		Project:        cfg.Jira.Project,
		RetryCount:     cfg.Jira.RetryCount,
		RetryDelay:     cfg.Jira.RetryDelay,
		Timeout:        cfg.Jira.Timeout,
		ConnectTimeout: cfg.Jira.ConnectTimeout,
	})
}

// WebFS возвращает встроенный фронтенд как fs.FS для HTTP-сервера.
func WebFS() fs.FS {
	return static.Files
}
