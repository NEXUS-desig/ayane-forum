package webui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/quick"
)

// 属性：任意请求路径都不能读出 web.dir 之外的文件；/api/* 必须返回 JSON。
func TestRandomPathsNeverEscapeOrLeak(t *testing.T) {
	r, dir := newTestEngine(t)
	secretPath := filepath.Join(filepath.Dir(dir), "secret-property.txt")
	if err := os.WriteFile(secretPath, []byte("SECRET-PROPERTY"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(secretPath) })

	f := func(raw string) bool {
		path := "/" + strings.TrimLeft(raw, "/")
		req := httptest.NewRequest("GET", "/", nil)
		req.URL.Path = path
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		body := w.Body.String()
		if strings.Contains(body, "SECRET-PROPERTY") {
			t.Logf("leaked for path %q", path)
			return false
		}
		if strings.HasPrefix(path, "/api/") {
			return strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")
		}
		return true
	}

	if err := quick.Check(f, &quick.Config{MaxCount: 250}); err != nil {
		t.Fatal(err)
	}
}
