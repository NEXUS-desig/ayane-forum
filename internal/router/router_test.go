package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"forum/internal/model"
	"forum/internal/router"
	"forum/pkg/auth"
	"forum/pkg/captcha"
)

type apiResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

func setupRouter(t *testing.T) (*gin.Engine, *gorm.DB, *redis.Client, *auth.JWTIssuer) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(
		&model.User{}, &model.UserAvatar{}, &model.Category{}, &model.Post{}, &model.Comment{},
		&model.PostLike{}, &model.CommentLike{}, &model.PostFavorite{}, &model.PostSubscription{},
		&model.CategorySubscription{}, &model.Notification{}, &model.Conversation{}, &model.Message{},
		&model.ChatGroup{}, &model.ChatGroupMember{}, &model.ChatGroupMessage{}, &model.AuditLog{},
	); err != nil {
		t.Fatal(err)
	}
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	issuer := &auth.JWTIssuer{Secret: "integration-secret-0123456789abcdef", TTL: time.Hour, Issuer: "forum"}
	uploadDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	r := router.New(router.Deps{
		DB:            db,
		Redis:         rdb,
		Logger:        newTestLogger(),
		JWTIssuer:     issuer,
		CaptchaMgr:    captcha.NewManager(rdb),
		UploadDir:     uploadDir,
		UploadMaxSize: 5 << 20,
		ShutdownCtx:   ctx,
	})
	return r, db, rdb, issuer
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func request(t *testing.T, r *gin.Engine, method, path, token string, body any) (int, *apiResponse) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var resp apiResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, &resp
}

// captcha 获取验证码并从 Redis 取出答案（仅测试用）。
func captchaFor(t *testing.T, r *gin.Engine, rdb *redis.Client) (string, string) {
	t.Helper()
	code, resp := request(t, r, http.MethodGet, "/api/captcha", "", nil)
	if code != http.StatusOK {
		t.Fatalf("captcha status = %d", code)
	}
	var data struct {
		ID string `json:"captcha_id"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatal(err)
	}
	ans, err := rdb.Get(context.Background(), "captcha:"+data.ID).Result()
	if err != nil {
		t.Fatalf("read captcha answer: %v", err)
	}
	return data.ID, ans
}

func registerAndLogin(t *testing.T, r *gin.Engine, rdb *redis.Client, username, password string) string {
	t.Helper()
	id, ans := captchaFor(t, r, rdb)
	code, resp := request(t, r, http.MethodPost, "/api/register", "", map[string]any{
		"username": username, "password": password, "nickname": username,
		"captcha_id": id, "captcha_code": ans,
	})
	if code != http.StatusOK {
		t.Fatalf("register status = %d msg=%s", code, resp.Msg)
	}
	id, ans = captchaFor(t, r, rdb)
	code, resp = request(t, r, http.MethodPost, "/api/login", "", map[string]any{
		"username": username, "password": password,
		"captcha_id": id, "captcha_code": ans,
	})
	if code != http.StatusOK {
		t.Fatalf("login status = %d msg=%s", code, resp.Msg)
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil || data.Token == "" {
		t.Fatalf("login data: %s (%v)", resp.Data, err)
	}
	return data.Token
}

func TestAPIFlowAndAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, db, rdb, _ := setupRouter(t)

	// 未登录访问受保护接口
	if code, _ := request(t, r, http.MethodGet, "/api/profile", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous profile status = %d, want 401", code)
	}

	token := registerAndLogin(t, r, rdb, "alice", "secret1")
	if code, _ := request(t, r, http.MethodGet, "/api/profile", token, nil); code != http.StatusOK {
		t.Fatalf("profile status = %d", code)
	}
	// 普通用户不能访问管理员接口
	if code, _ := request(t, r, http.MethodPut, "/api/categories", token, map[string]any{"name": "x"}); code != http.StatusForbidden {
		t.Fatalf("admin route status = %d, want 403", code)
	}

	cat := &model.Category{Name: "综合"}
	if err := db.Create(cat).Error; err != nil {
		t.Fatal(err)
	}
	code, resp := request(t, r, http.MethodPost, "/api/posts", token, map[string]any{
		"category_id": cat.ID, "title": "hello", "content": "world",
	})
	if code != http.StatusOK {
		t.Fatalf("create post status = %d msg=%s", code, resp.Msg)
	}
	var post struct {
		ID uint64 `json:"id"`
	}
	if err := json.Unmarshal(resp.Data, &post); err != nil || post.ID == 0 {
		t.Fatalf("post data: %s", resp.Data)
	}

	// 评论 + 点赞 + 收藏 + 通知
	if code, _ := request(t, r, http.MethodPost, "/api/comments", token, map[string]any{
		"post_id": post.ID, "content": "nice",
	}); code != http.StatusOK {
		t.Fatalf("comment status = %d", code)
	}
	code, resp = request(t, r, http.MethodGet, fmt.Sprintf("/api/posts/%d/comments", post.ID), token, nil)
	if code != http.StatusOK {
		t.Fatalf("list comments status = %d", code)
	}
	var commentList struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(resp.Data, &commentList)
	if commentList.Total != 1 {
		t.Fatalf("comments total = %d, want 1", commentList.Total)
	}

	// 邮箱隐私：公开列表中的作者不得包含 email；本人 /profile 仍返回 email
	if err := db.Model(&model.User{}).Where("username = ?", "alice").
		Update("email", "alice@example.com").Error; err != nil {
		t.Fatal(err)
	}
	code, resp = request(t, r, http.MethodGet, fmt.Sprintf("/api/posts/%d/comments", post.ID), token, nil)
	if code != http.StatusOK {
		t.Fatalf("comments status = %d", code)
	}
	if strings.Contains(string(resp.Data), "alice@example.com") {
		t.Fatalf("comment author leaked email: %s", resp.Data)
	}
	code, resp = request(t, r, http.MethodGet, "/api/profile", token, nil)
	if code != http.StatusOK {
		t.Fatalf("profile status = %d", code)
	}
	if !strings.Contains(string(resp.Data), "alice@example.com") {
		t.Fatalf("self profile should include email: %s", resp.Data)
	}
	if code, _ := request(t, r, http.MethodPost, fmt.Sprintf("/api/posts/%d/likes", post.ID), token, nil); code != http.StatusOK {
		t.Fatalf("like status = %d", code)
	}
	if code, _ := request(t, r, http.MethodPost, fmt.Sprintf("/api/posts/%d/favorites", post.ID), token, nil); code != http.StatusOK {
		t.Fatalf("favorite status = %d", code)
	}
	code, resp = request(t, r, http.MethodGet, "/api/me/favorites", token, nil)
	if code != http.StatusOK {
		t.Fatalf("favorites status = %d", code)
	}
	var favList struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(resp.Data, &favList)
	if favList.Total != 1 {
		t.Fatalf("favorites total = %d, want 1", favList.Total)
	}

	// 修改密码后旧 token 立即失效
	if code, _ := request(t, r, http.MethodPut, "/api/password", token, map[string]any{
		"old_password": "secret1", "new_password": "newpass1",
	}); code != http.StatusOK {
		t.Fatalf("change password status = %d", code)
	}
	if code, _ := request(t, r, http.MethodGet, "/api/profile", token, nil); code != http.StatusUnauthorized {
		t.Fatalf("old token after password change = %d, want 401", code)
	}

	newToken := registerAndLoginExisting(t, r, rdb, "alice", "newpass1")
	if code, _ := request(t, r, http.MethodGet, "/api/profile", newToken, nil); code != http.StatusOK {
		t.Fatalf("new token status = %d", code)
	}
	// 登出后 token 进入黑名单
	if code, _ := request(t, r, http.MethodPost, "/api/auth/logout", newToken, nil); code != http.StatusOK {
		t.Fatalf("logout status = %d", code)
	}
	if code, _ := request(t, r, http.MethodGet, "/api/profile", newToken, nil); code != http.StatusUnauthorized {
		t.Fatalf("logged-out token status = %d, want 401", code)
	}
}

// registerAndLoginExisting 只登录（用户已存在）。
func registerAndLoginExisting(t *testing.T, r *gin.Engine, rdb *redis.Client, username, password string) string {
	t.Helper()
	id, ans := captchaFor(t, r, rdb)
	code, resp := request(t, r, http.MethodPost, "/api/login", "", map[string]any{
		"username": username, "password": password,
		"captcha_id": id, "captcha_code": ans,
	})
	if code != http.StatusOK {
		t.Fatalf("login status = %d msg=%s", code, resp.Msg)
	}
	var data struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil || data.Token == "" {
		t.Fatalf("login data: %s", resp.Data)
	}
	return data.Token
}

func TestUploadsNoDirectoryListingAndNoTraversal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, _, _, _ := setupRouter(t)
	// 目录列表关闭
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/uploads/avatars/", nil))
	if w.Code == http.StatusOK {
		t.Fatalf("directory listing should be disabled, got 200 body=%q", w.Body.String())
	}
	// 路径穿越不能读到仓库文件
	for _, p := range []string{"/uploads/../go.mod", "/uploads/%2e%2e/go.mod", "/uploads/..%2fgo.mod"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if strings.Contains(w.Body.String(), "module forum") {
			t.Fatalf("path traversal via %s leaked go.mod", p)
		}
	}
}

func TestBodyLimitRejectsHugeRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, _, rdb, _ := setupRouter(t)
	big := strings.Repeat("a", 9<<20)
	w := httptest.NewRecorder()
	body := fmt.Sprintf(`{"username":"%s","password":"x","captcha_id":"a","captcha_code":"b"}`, big)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code == http.StatusOK {
		t.Fatal("oversized body should not be accepted")
	}
	// 确保限流器/服务端仍可用
	if id, ans := captchaFor(t, r, rdb); id == "" || ans == "" {
		t.Fatal("server unusable after oversized request")
	}
}
