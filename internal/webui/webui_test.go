package webui

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestEngine(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("INDEX"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Register(r, dir, slog.Default())
	return r, dir
}

func do(r *gin.Engine, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSPAFallbackAndAssets(t *testing.T) {
	r, _ := newTestEngine(t)

	if w := do(r, http.MethodGet, "/"); w.Code != http.StatusOK || w.Body.String() != "INDEX" {
		t.Fatalf("root: code=%d body=%q", w.Code, w.Body.String())
	}
	if w := do(r, http.MethodGet, "/login"); w.Code != http.StatusOK || w.Body.String() != "INDEX" {
		t.Fatalf("spa route: code=%d body=%q", w.Code, w.Body.String())
	}
	w := do(r, http.MethodGet, "/assets/app.js")
	if w.Code != http.StatusOK || w.Body.String() != "console.log(1)" {
		t.Fatalf("asset: code=%d body=%q", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset cache = %q", got)
	}
}

func TestAPINotFoundIsJSON(t *testing.T) {
	r, _ := newTestEngine(t)
	w := do(r, http.MethodGet, "/api/missing")
	if w.Code != http.StatusNotFound {
		t.Fatalf("code = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
}

func TestNoPathTraversal(t *testing.T) {
	r, dir := newTestEngine(t)
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	if err := os.WriteFile(secret, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(secret) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.URL.Path = "/../secret.txt"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Body.String() == "SECRET" {
		t.Fatal("path traversal leaked a file outside web.dir")
	}
}
