// Package webui serves the built single-page frontend from a directory and
// falls back to index.html for client-side routes.
package webui

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// Register wires the SPA into the engine's NoRoute handler. When dir is empty
// or missing, API-only mode is kept (development uses the Vite dev server).
func Register(r *gin.Engine, dir string, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	if dir == "" {
		logger.Warn("web.dir is empty; SPA serving disabled")
		return
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		logger.Warn("invalid web.dir; SPA serving disabled", "dir", dir, "error", err)
		return
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		logger.Warn("web.dir not found; SPA serving disabled", "dir", abs)
		return
	}
	indexPath := filepath.Join(abs, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		logger.Warn("web.dir has no index.html; SPA serving disabled", "dir", abs)
		return
	}

	fileServer := http.FileServer(http.Dir(abs))

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") ||
			strings.HasPrefix(path, "/uploads") ||
			path == "/health" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "not found"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}

		clean := filepath.Clean("/" + path)
		target := filepath.Join(abs, clean)
		if target != abs && !strings.HasPrefix(target, abs+string(os.PathSeparator)) {
			c.Status(http.StatusNotFound)
			return
		}

		c.Header("X-Content-Type-Options", "nosniff")
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			if strings.HasPrefix(path, "/assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		c.Header("Cache-Control", "no-cache")
		c.File(indexPath)
	})
}
