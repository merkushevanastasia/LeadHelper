package main

import (
	"context"
	"fmt"
	"os"

	"leadhelper/internal/config"
	"leadhelper/internal/di"
	"leadhelper/internal/logs"
	"leadhelper/internal/repository"
)

func main() {
	cfg := config.Load()

	logger, logFile, err := logs.New(cfg.Logging.Level, cfg.Logging.File)
	if err != nil {
		fmt.Fprintf(os.Stderr, "leadhelper: инициализация логгера: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()

	ctx := context.Background()
	if cfg.Database.DSN == "" {
		logger.Error("DSN пуст: внешний PostgreSQL обязателен (docker-compose, config/database.json или LEADHELPER_DSN)")
		os.Exit(1)
	}
	db, err := repository.New(ctx, cfg.Database.DSN)
	if err != nil {
		logger.Error("подключение к PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("внешний PostgreSQL подключён, миграции применены")

	app, err := di.InitializeApp(cfg, db.SQL, logger)
	if err != nil {
		logger.Error("сборка зависимостей", "error", err)
		os.Exit(1)
	}

	logger.Info("сервер слушает", "addr", cfg.Server.Addr)
	if err := app.Server.Run(cfg.Server.Addr); err != nil {
		logger.Error("сервер остановлен с ошибкой", "error", err)
		os.Exit(1)
	}
	logger.Info("завершение работы")
}
