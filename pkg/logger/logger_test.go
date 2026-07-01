package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestInit(t *testing.T) {
	dir := t.TempDir()
	lg := Init("info", dir, 1, 1, 1)
	if lg == nil {
		t.Fatal("Init returned nil")
	}
	lg.Info("test-message", "key", "value")

	logFile := filepath.Join(dir, "app.log")
	if _, err := os.Stat(logFile); err != nil {
		t.Fatalf("log file not created: %v", err)
	}
}

func TestLevel(t *testing.T) {
	dir := t.TempDir()
	lg := Init("warn", dir, 1, 1, 1)
	if !lg.Enabled(nil, slog.LevelWarn) {
		t.Error("warn should be enabled")
	}
	if lg.Enabled(nil, slog.LevelInfo) {
		t.Error("info should be disabled when level=warn")
	}
}
