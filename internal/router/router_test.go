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
		&model.ExpLog{}, &model.CircleMember{}, &model.Follow{}, &model.Checkin{},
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

// TestCommunityAPIFlow 覆盖圈子、关注、公开主页、动态流、签到、排行榜的新接口契约。
func TestCommunityAPIFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, db, rdb, _ := setupRouter(t)
	aliceToken := registerAndLogin(t, r, rdb, "alice", "password123")
	bobToken := registerAndLogin(t, r, rdb, "bob", "password123")

	var alice, bob model.User
	if err := db.Where("username = ?", "alice").First(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("username = ?", "bob").First(&bob).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.User{}).Where("id = ?", bob.ID).Update("email", "bob@example.com").Error; err != nil {
		t.Fatal(err)
	}
	cat := &model.Category{Name: "MC", Description: "minecraft", Color: "#123456"}
	if err := db.Create(cat).Error; err != nil {
		t.Fatal(err)
	}

	// 圈子：加入 / 重复加入 / 列表 joined / 退出
	code, resp := request(t, r, http.MethodPost, fmt.Sprintf("/api/categories/%d/membership", cat.ID), aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("join membership status = %d msg=%s", code, resp.Msg)
	}
	var membership struct {
		Joined      bool `json:"joined"`
		MemberCount int  `json:"member_count"`
	}
	if err := json.Unmarshal(resp.Data, &membership); err != nil || !membership.Joined || membership.MemberCount != 1 {
		t.Fatalf("join membership data = %s", resp.Data)
	}
	code, resp = request(t, r, http.MethodPost, fmt.Sprintf("/api/categories/%d/membership", cat.ID), aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &membership)
	if code != http.StatusOK || membership.MemberCount != 1 {
		t.Fatalf("duplicate join status=%d data=%s", code, resp.Data)
	}
	code, resp = request(t, r, http.MethodGet, "/api/categories", aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("categories status = %d", code)
	}
	var cats []struct {
		ID          uint64 `json:"id"`
		Description string `json:"description"`
		Color       string `json:"color"`
		MemberCount int    `json:"member_count"`
		Joined      bool   `json:"joined"`
	}
	if err := json.Unmarshal(resp.Data, &cats); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range cats {
		if c.ID == cat.ID {
			found = true
			if !c.Joined || c.MemberCount != 1 || c.Color != "#123456" || c.Description != "minecraft" {
				t.Fatalf("category item = %+v", c)
			}
		}
	}
	if !found {
		t.Fatal("category not in list")
	}
	code, resp = request(t, r, http.MethodDelete, fmt.Sprintf("/api/categories/%d/membership", cat.ID), aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &membership)
	if code != http.StatusOK || membership.Joined || membership.MemberCount != 0 {
		t.Fatalf("leave membership status=%d data=%s", code, resp.Data)
	}
	if code, _ := request(t, r, http.MethodPost, "/api/categories/9999/membership", aliceToken, nil); code != http.StatusNotFound {
		t.Fatalf("join missing category status = %d, want 404", code)
	}

	// 关注：不能关注自己 / 不存在 / 幂等 / 粉丝列表
	if code, _ := request(t, r, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", alice.ID), aliceToken, nil); code != http.StatusBadRequest {
		t.Fatalf("self follow status = %d, want 400", code)
	}
	if code, _ := request(t, r, http.MethodPost, "/api/users/9999/follow", aliceToken, nil); code != http.StatusNotFound {
		t.Fatalf("missing follow status = %d, want 404", code)
	}
	code, resp = request(t, r, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", bob.ID), aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("follow status = %d msg=%s", code, resp.Msg)
	}
	var followData struct {
		Following      bool `json:"following"`
		FollowersCount int  `json:"followers_count"`
	}
	_ = json.Unmarshal(resp.Data, &followData)
	if !followData.Following || followData.FollowersCount != 1 {
		t.Fatalf("follow data = %s", resp.Data)
	}
	code, resp = request(t, r, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", bob.ID), aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &followData)
	if code != http.StatusOK || followData.FollowersCount != 1 {
		t.Fatalf("duplicate follow status=%d data=%s", code, resp.Data)
	}
	code, resp = request(t, r, http.MethodGet, fmt.Sprintf("/api/users/%d/followers", bob.ID), aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("followers status = %d", code)
	}
	var followers struct {
		Items []struct {
			ID       uint64 `json:"id"`
			Username string `json:"username"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	_ = json.Unmarshal(resp.Data, &followers)
	if followers.Total != 1 || len(followers.Items) != 1 || followers.Items[0].Username != "alice" {
		t.Fatalf("followers = %s", resp.Data)
	}
	var noticeCount int64
	db.Model(&model.Notification{}).
		Where("user_id = ? AND type = ?", bob.ID, model.NotificationTypeFollow).Count(&noticeCount)
	if noticeCount != 1 {
		t.Fatalf("follow notifications = %d, want 1", noticeCount)
	}

	// 发帖（bob / alice）
	code, resp = request(t, r, http.MethodPost, "/api/posts", bobToken, map[string]any{
		"category_id": cat.ID, "title": "bob post", "content": "hello",
	})
	if code != http.StatusOK {
		t.Fatalf("bob create post status = %d msg=%s", code, resp.Msg)
	}
	code, resp = request(t, r, http.MethodPost, "/api/posts", aliceToken, map[string]any{
		"category_id": cat.ID, "title": "alice post", "content": "hello",
	})
	if code != http.StatusOK {
		t.Fatalf("alice create post status = %d msg=%s", code, resp.Msg)
	}

	// 公开主页：不含邮箱、统计、关注状态
	code, resp = request(t, r, http.MethodGet, fmt.Sprintf("/api/users/%d", bob.ID), aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("public profile status = %d msg=%s", code, resp.Msg)
	}
	if strings.Contains(string(resp.Data), "bob@example.com") {
		t.Fatalf("public profile leaked email: %s", resp.Data)
	}
	var profile struct {
		User struct {
			ID             uint64 `json:"id"`
			Username       string `json:"username"`
			Level          int    `json:"level"`
			Exp            int    `json:"exp"`
			FollowersCount int    `json:"followers_count"`
			FollowingCount int    `json:"following_count"`
		} `json:"user"`
		IsFollowing bool `json:"is_following"`
		IsSelf      bool `json:"is_self"`
		Stats       struct {
			Posts         int64 `json:"posts"`
			Comments      int64 `json:"comments"`
			LikesReceived int64 `json:"likes_received"`
		} `json:"stats"`
		RecentPosts []struct {
			ID     uint64 `json:"id"`
			Title  string `json:"title"`
			Author *struct {
				Username string `json:"username"`
				Level    int    `json:"level"`
			} `json:"author"`
		} `json:"recent_posts"`
	}
	if err := json.Unmarshal(resp.Data, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.User.ID != bob.ID || profile.User.Exp != 10 || profile.User.FollowersCount != 1 ||
		profile.IsFollowing != true || profile.IsSelf {
		t.Fatalf("profile = %s", resp.Data)
	}
	if profile.Stats.Posts != 1 || profile.Stats.Comments != 0 {
		t.Fatalf("profile stats = %+v", profile.Stats)
	}
	if len(profile.RecentPosts) != 1 || profile.RecentPosts[0].Title != "bob post" ||
		profile.RecentPosts[0].Author == nil || profile.RecentPosts[0].Author.Username != "bob" {
		t.Fatalf("recent posts = %s", resp.Data)
	}

	code, resp = request(t, r, http.MethodGet, fmt.Sprintf("/api/users/%d/posts", bob.ID), aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("user posts status = %d", code)
	}
	var userPosts struct {
		Items []struct {
			Title string `json:"title"`
		} `json:"items"`
		Total      int64 `json:"total"`
		PageSize   int   `json:"page_size"`
		TotalPages int   `json:"total_pages"`
	}
	_ = json.Unmarshal(resp.Data, &userPosts)
	if userPosts.Total != 1 || len(userPosts.Items) != 1 || userPosts.Items[0].Title != "bob post" || userPosts.PageSize != 20 {
		t.Fatalf("user posts = %s", resp.Data)
	}

	// 动态流：latest 带 author / circle
	code, resp = request(t, r, http.MethodGet, "/api/feed?scope=latest&page=1&page_size=5", aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("feed status = %d msg=%s", code, resp.Msg)
	}
	var feed struct {
		Items []struct {
			ID     uint64 `json:"id"`
			Title  string `json:"title"`
			Author *struct {
				Username string `json:"username"`
				Level    int    `json:"level"`
			} `json:"author"`
			Circle *struct {
				ID    uint64 `json:"id"`
				Name  string `json:"name"`
				Color string `json:"color"`
			} `json:"circle"`
		} `json:"items"`
		Total      int64 `json:"total"`
		Page       int   `json:"page"`
		PageSize   int   `json:"page_size"`
		TotalPages int   `json:"total_pages"`
	}
	if err := json.Unmarshal(resp.Data, &feed); err != nil {
		t.Fatal(err)
	}
	if feed.Total != 2 || len(feed.Items) != 2 || feed.PageSize != 5 || feed.TotalPages != 1 {
		t.Fatalf("feed = %s", resp.Data)
	}
	for _, it := range feed.Items {
		if it.Author == nil || it.Author.Username == "" || it.Circle == nil || it.Circle.ID != cat.ID || it.Circle.Color != "#123456" {
			t.Fatalf("feed item meta = %+v", it)
		}
	}
	code, resp = request(t, r, http.MethodGet, "/api/feed?scope=following&page_size=5", aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("following feed status = %d", code)
	}
	_ = json.Unmarshal(resp.Data, &feed)
	if feed.Total != 1 || len(feed.Items) != 1 || feed.Items[0].Title != "bob post" {
		t.Fatalf("following feed = %s", resp.Data)
	}
	if code, _ := request(t, r, http.MethodGet, "/api/feed?scope=bad", aliceToken, nil); code != http.StatusBadRequest {
		t.Fatalf("invalid scope status = %d, want 400", code)
	}

	// 签到：首次成功、重复 already、状态字段
	code, resp = request(t, r, http.MethodGet, "/api/checkin/status", aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("checkin status = %d", code)
	}
	var status struct {
		CheckedInToday bool `json:"checked_in_today"`
		Streak         int  `json:"streak"`
		TotalDays      int  `json:"total_days"`
		TodayExp       int  `json:"today_exp"`
	}
	_ = json.Unmarshal(resp.Data, &status)
	if status.CheckedInToday || status.TotalDays != 0 {
		t.Fatalf("initial checkin status = %s", resp.Data)
	}
	code, resp = request(t, r, http.MethodPost, "/api/checkin", aliceToken, nil)
	var checkin struct {
		CheckedInToday bool    `json:"checked_in_today"`
		Already        bool    `json:"already"`
		Streak         int     `json:"streak"`
		GainedExp      int     `json:"gained_exp"`
		Level          int     `json:"level"`
		Exp            int     `json:"exp"`
		NextLevelExp   int     `json:"next_level_exp"`
		Progress       float64 `json:"progress"`
	}
	if err := json.Unmarshal(resp.Data, &checkin); err != nil || code != http.StatusOK {
		t.Fatalf("checkin status=%d data=%s", code, resp.Data)
	}
	if !checkin.CheckedInToday || checkin.Already || checkin.Streak != 1 || checkin.GainedExp != 5 {
		t.Fatalf("first checkin = %s", resp.Data)
	}
	if checkin.Exp != 15 || checkin.Level != 1 || checkin.NextLevelExp != 100 || checkin.Progress != 0.15 {
		t.Fatalf("checkin exp = %s", resp.Data)
	}
	code, resp = request(t, r, http.MethodPost, "/api/checkin", aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &checkin)
	if code != http.StatusOK || !checkin.Already || checkin.GainedExp != 0 || checkin.Exp != 15 {
		t.Fatalf("duplicate checkin status=%d data=%s", code, resp.Data)
	}
	code, resp = request(t, r, http.MethodGet, "/api/checkin/status", aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &status)
	if !status.CheckedInToday || status.Streak != 1 || status.TotalDays != 1 || status.TodayExp != 5 {
		t.Fatalf("checkin status after = %s", resp.Data)
	}

	// 排行榜：week 窗口内 exp 倒序；非法 period 400
	code, resp = request(t, r, http.MethodGet, "/api/leaderboard?period=week&limit=20", aliceToken, nil)
	if code != http.StatusOK {
		t.Fatalf("leaderboard status = %d msg=%s", code, resp.Msg)
	}
	var board struct {
		Period string `json:"period"`
		Items  []struct {
			Rank int `json:"rank"`
			User struct {
				ID       uint64 `json:"id"`
				Username string `json:"username"`
				Level    int    `json:"level"`
			} `json:"user"`
			Exp         int `json:"exp"`
			Posts       int `json:"posts"`
			Comments    int `json:"comments"`
			CheckinDays int `json:"checkin_days"`
		} `json:"items"`
	}
	if err := json.Unmarshal(resp.Data, &board); err != nil {
		t.Fatal(err)
	}
	if board.Period != "week" || len(board.Items) < 2 {
		t.Fatalf("leaderboard = %s", resp.Data)
	}
	if board.Items[0].User.ID != alice.ID || board.Items[0].Exp != 15 || board.Items[0].CheckinDays != 1 {
		t.Fatalf("leaderboard first = %+v", board.Items[0])
	}
	code, resp = request(t, r, http.MethodGet, "/api/leaderboard?period=week&limit=1", aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &board)
	if code != http.StatusOK || len(board.Items) != 1 {
		t.Fatalf("leaderboard limit = %s", resp.Data)
	}
	if code, _ := request(t, r, http.MethodGet, "/api/leaderboard?period=year", aliceToken, nil); code != http.StatusBadRequest {
		t.Fatalf("invalid period status = %d, want 400", code)
	}

	// 取消关注幂等
	code, resp = request(t, r, http.MethodDelete, fmt.Sprintf("/api/users/%d/follow", bob.ID), aliceToken, nil)
	_ = json.Unmarshal(resp.Data, &followData)
	if code != http.StatusOK || followData.Following || followData.FollowersCount != 0 {
		t.Fatalf("unfollow status=%d data=%s", code, resp.Data)
	}
	if code, _ := request(t, r, http.MethodGet, fmt.Sprintf("/api/users/%d", bob.ID), "", nil); code != http.StatusUnauthorized {
		t.Fatalf("new endpoints should require auth, got %d", code)
	}
}

func TestHealthAndRobotsEndpoints(t *testing.T) {
	r, _, _, _ := setupRouter(t)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("/api/health = %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("/robots.txt status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("/robots.txt content-type = %q", ct)
	}
	if !strings.Contains(w.Body.String(), "Disallow: /") {
		t.Fatalf("/robots.txt body = %q", w.Body.String())
	}
}
