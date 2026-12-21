package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"forum/internal/model"
	"forum/pkg/auth"
)

type fakeSessionRepo struct {
	blacklist map[string]bool
	versions  map[uint64]int64
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{blacklist: map[string]bool{}, versions: map[uint64]int64{}}
}

func (f *fakeSessionRepo) Blacklist(ctx context.Context, token string, ttl time.Duration) error {
	f.blacklist[token] = true
	return nil
}

func (f *fakeSessionRepo) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	return f.blacklist[token], nil
}

func (f *fakeSessionRepo) TokenVersion(ctx context.Context, userID uint64) (int64, error) {
	return f.versions[userID], nil
}

func (f *fakeSessionRepo) BumpTokenVersion(ctx context.Context, userID uint64) (int64, error) {
	f.versions[userID]++
	return f.versions[userID], nil
}

type staticUserLookup struct{ user *model.User }

func (s staticUserLookup) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return s.user, nil
}

func newAuthedRouter(issuer *auth.JWTIssuer, sessions *fakeSessionRepo, u *model.User) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Auth(issuer, sessions, staticUserLookup{user: u}))
	r.GET("/who", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"uid": c.GetUint64(ContextUserID)})
	})
	return r
}

func doReq(r *gin.Engine, token string) int {
	req := httptest.NewRequest(http.MethodGet, "/who", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestAuthTokenVersionInvalidatesOldTokens(t *testing.T) {
	issuer := &auth.JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	sessions := newFakeSessionRepo()
	user := &model.User{ID: 1, Role: model.RoleUser}
	r := newAuthedRouter(issuer, sessions, user)

	oldToken, _ := issuer.IssueWithVersion(1, 0, 0)
	if code := doReq(r, oldToken); code != http.StatusOK {
		t.Fatalf("version 0 token code = %d, want 200", code)
	}

	// 修改密码后版本 +1，旧 token 失效
	if _, err := sessions.BumpTokenVersion(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if code := doReq(r, oldToken); code != http.StatusUnauthorized {
		t.Fatalf("stale token code = %d, want 401", code)
	}

	// 重新登录签发的新版本 token 可用
	newToken, _ := issuer.IssueWithVersion(1, 0, 1)
	if code := doReq(r, newToken); code != http.StatusOK {
		t.Fatalf("new version token code = %d, want 200", code)
	}
}

func TestAuthRejectsBlacklistedToken(t *testing.T) {
	issuer := &auth.JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	sessions := newFakeSessionRepo()
	r := newAuthedRouter(issuer, sessions, &model.User{ID: 1})
	tok, _ := issuer.Issue(1, 0)
	_ = sessions.Blacklist(context.Background(), tok, time.Hour)
	if code := doReq(r, tok); code != http.StatusUnauthorized {
		t.Fatalf("blacklisted token code = %d, want 401", code)
	}
}

func TestRequireRoleMissingRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequireRole(model.RoleAdmin))
	r.GET("/admin", func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d, want 401", w.Code)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	now := time.Now()
	if !rl.Allow("1.2.3.4", now) || !rl.Allow("1.2.3.4", now) {
		t.Fatal("first two requests should be allowed")
	}
	if rl.Allow("1.2.3.4", now) {
		t.Fatal("third request should be rejected")
	}
	if !rl.Allow("5.6.7.8", now) {
		t.Fatal("different client should be allowed")
	}
	if !rl.Allow("1.2.3.4", now.Add(2*time.Minute)) {
		t.Fatal("request after window should be allowed")
	}
}

func TestRateLimiterMiddleware429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(NewRateLimiter(1, time.Minute).Middleware())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	for i, want := range []int{http.StatusOK, http.StatusTooManyRequests} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		if w.Code != want {
			t.Fatalf("request %d code = %d, want %d", i+1, w.Code, want)
		}
	}
}

func TestBodyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(BodyLimit(8))
	r.POST("/echo", func(c *gin.Context) {
		b, err := io.ReadAll(c.Request.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				c.Status(http.StatusRequestEntityTooLarge)
				return
			}
			c.Status(http.StatusBadRequest)
			return
		}
		c.String(http.StatusOK, string(b))
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("0123456789abcdef"))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("code = %d, want 413", w.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := w.Header().Get("Referrer-Policy"); got == "" {
		t.Fatal("Referrer-Policy missing")
	}
}
