package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Init 初始化 slog.Logger，同时输出到 stdout 和滚动文件。
func Init(level string, logDir string, maxSizeMB, maxBackups, maxAgeDays int) *slog.Logger {
	lvl := parseLevel(level)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		// 目录创建失败时退化为仅 stdout
		handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl, AddSource: true})
		return slog.New(handler)
	}
	fileWriter := &lumberjack.Logger{
		Filename:   filepath.Join(logDir, "app.log"),
		MaxSize:    maxSizeMB,
		MaxBackups: maxBackups,
		MaxAge:     maxAgeDays,
		LocalTime:  true,
	}
	multi := io.MultiWriter(os.Stdout, fileWriter)
	handler := slog.NewTextHandler(multi, &slog.HandlerOptions{Level: lvl, AddSource: true})
	return slog.New(handler)
}

func parseLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
