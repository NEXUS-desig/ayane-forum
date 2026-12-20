package logger

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// tempLogDir 返回一个测试日志目录。lumberjack 会一直持有日志文件句柄，
// Windows 上 t.TempDir 的强制清理会因此失败；这里忽略清理错误。
func tempLogDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "forum-logger-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func TestInit(t *testing.T) {
	dir := tempLogDir(t)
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
	dir := tempLogDir(t)
	lg := Init("warn", dir, 1, 1, 1)
	if !lg.Enabled(nil, slog.LevelWarn) {
		t.Error("warn should be enabled")
	}
	if lg.Enabled(nil, slog.LevelInfo) {
		t.Error("info should be disabled when level=warn")
	}
}
