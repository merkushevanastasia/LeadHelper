//go:build wireinject

package di

import (
	"database/sql"
	"log/slog"

	"github.com/google/wire"

	"leadhelper/internal/config"
	"leadhelper/internal/handler"
	"leadhelper/internal/repository/postgres"
	"leadhelper/internal/service"
)

// ProviderSet — полный набор провайдеров приложения: хранилища поверх
var ProviderSet = wire.NewSet(
	postgres.Providers,
	service.NewProjectService,
	service.NewRepositoryService,
	service.NewBranchService,
	service.NewLabelService,
	service.NewDecompositionService,
	service.NewTaskService,
	service.NewNoteService,
	service.NewChecklistService,
	service.NewReleaseService,
	service.NewFileService,
	NewAuthServiceFromConfig,
	NewJiraClientFromConfig,
	WebFS,
	handler.NewServer,
	wire.Struct(new(App), "Server"),
)

// InitializeApp строит граф зависимостей приложения. sqlDB — пул соединений
func InitializeApp(cfg config.Config, sqlDB *sql.DB, logger *slog.Logger) (*App, error) {
	wire.Build(ProviderSet)
	return nil, nil
}
