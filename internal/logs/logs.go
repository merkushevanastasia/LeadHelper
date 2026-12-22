// Package logs настраивает детальное логирование приложения: вывод в
// консоль и в файл одновременно, уровень логирования конфигурируется
// через LEADHELPER_LOG_LEVEL (debug, info, warn, error).
package logs

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// New создаёт логгер с двумя выходными потоками: консоль и файл. Уровень
// определяется по level ("debug", "info", "warn", "error"; по умолчанию
// info). Файл создаётся при первом выводе; каталог файла создаётся
// автоматически. Возвращает логгер и closable-файл (или nil, если файл не
// нужен).
func New(level, filePath string) (*slog.Logger, *os.File, error) {
	h := parseLevel(level)
	writers := []io.Writer{os.Stdout}
	var file *os.File
	if filePath != "" {
		if dir := filepath.Dir(filePath); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, nil, fmt.Errorf("logs: создать каталог лога: %w", err)
			}
		}
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, nil, fmt.Errorf("logs: открыть файл лога: %w", err)
		}
		file = f
		writers = append(writers, f)
	}
	multi := io.MultiWriter(writers...)
	logger := slog.New(slog.NewTextHandler(multi, &slog.HandlerOptions{Level: h}))
	slog.SetDefault(logger)
	return logger, file, nil
}

// parseLevel разбирает строковый уровень логирования.
func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
