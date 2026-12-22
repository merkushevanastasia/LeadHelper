package logs

import (
	"log/slog"
	"os"
	"testing"
)

// TestParseLevel проверяет разбор уровней логирования.
func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"":      slog.LevelInfo,
		"bogus": slog.LevelInfo,
	}
	for in, want := range cases {
		if got := parseLevel(in); got != want {
			t.Errorf("parseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

// TestNewCreatesFile проверяет, что логгер пишется в файл.
func TestNewCreatesFile(t *testing.T) {
	dir := t.TempDir()
	logger, file, err := New("debug", dir+"/sub/app.log")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logger.Debug("test message")
	if file == nil {
		t.Fatal("ожидался файл лога")
	}
	if fi, err := os.Stat(dir + "/sub/app.log"); err != nil || fi.Size() == 0 {
		t.Fatalf("лог-файл не создан или пуст: %v", err)
	}
}
