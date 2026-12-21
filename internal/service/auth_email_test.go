package service

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/model"
	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

type fakeMailer struct {
	mu    sync.Mutex
	to    []string
	body  string
	calls int
	err   error
}

func (m *fakeMailer) Send(to []string, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	if m.err != nil {
		return m.err
	}
	m.to = to
	m.body = body
	return nil
}

var codeRe = regexp.MustCompile(`\b(\d{6})\b`)

func (m *fakeMailer) lastCode(t *testing.T) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	mm := codeRe.FindStringSubmatch(m.body)
	if len(mm) != 2 {
		t.Fatalf("no 6-digit code found in mail body: %q", m.body)
	}
	return mm[1]
}

func newTestAuthService(repo *stubUserRepo, mr *miniredis.Miniredis, mailer mailSender) (*authService, *redis.Client) {
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	svc := &authService{
		userRepo:  repo,
		jwtIssuer: &auth.JWTIssuer{Secret: "test-secret", TTL: time.Hour, Issuer: "forum"},
		rdb:       rdb,
		mailer:    mailer,
		logger:    slog.Default(),
	}
	return svc, rdb
}

func appErrCode(err error) int {
	var ae *apperr.AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return 0
}

func TestSendCode_NormalizeThrottleAndRetry(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{}
	svc, rdb := newTestAuthService(repo, mr, mailer)

	if err := svc.SendCode(context.Background(), "  Alice@Example.COM "); err != nil {
		t.Fatalf("SendCode: %v", err)
	}
	if mailer.calls != 1 {
		t.Fatalf("mailer calls = %d, want 1", mailer.calls)
	}
	if len(mailer.to) != 1 || mailer.to[0] != "alice@example.com" {
		t.Fatalf("mailer to = %v, want normalized lowercase", mailer.to)
	}
	code := mailer.lastCode(t)
	stored, err := rdb.Get(context.Background(), "regcode:alice@example.com").Result()
	if err != nil || stored != code {
		t.Fatalf("stored code = %q, err=%v, want %q", stored, err, code)
	}
	if ttl := mr.TTL("regcode:alice@example.com"); ttl <= 0 || ttl > 10*time.Minute {
		t.Fatalf("code ttl = %v, want within 10m", ttl)
	}

	// 大小写变体不能绕过 60 秒节流
	err = svc.SendCode(context.Background(), "ALICE@example.com")
	if appErrCode(err) != 42901 {
		t.Fatalf("second SendCode err = %v (code %d), want 42901", err, appErrCode(err))
	}
	if mailer.calls != 1 {
		t.Fatalf("throttled call should not send mail, calls = %d", mailer.calls)
	}

	mr.FastForward(61 * time.Second)
	if err := svc.SendCode(context.Background(), "alice@example.com"); err != nil {
		t.Fatalf("SendCode after throttle: %v", err)
	}
	if mailer.calls != 2 {
		t.Fatalf("mailer calls = %d, want 2", mailer.calls)
	}
}

func TestSendCode_DailyLimitPerEmail(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo, mr, mailer)
	for i := 0; i < emailCodeDailyLimit; i++ {
		if err := svc.SendCode(context.Background(), "daily@example.com"); err != nil {
			t.Fatalf("send %d: %v", i+1, err)
		}
		mr.FastForward(61 * time.Second)
	}
	err := svc.SendCode(context.Background(), "Daily@Example.com")
	if appErrCode(err) != 42902 {
		t.Fatalf("err = %v (code %d), want 42902 daily limit", err, appErrCode(err))
	}
	if mailer.calls != emailCodeDailyLimit {
		t.Fatalf("mailer calls = %d, want %d", mailer.calls, emailCodeDailyLimit)
	}
	// 其他邮箱不受影响
	if err := svc.SendCode(context.Background(), "other@example.com"); err != nil {
		t.Fatalf("other email: %v", err)
	}
}

func TestSendCode_RejectsDisplayNameAndRegisteredEmail(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo, mr, mailer)

	if err := svc.SendCode(context.Background(), "Alice <alice@example.com>"); appErrCode(err) != 40002 {
		t.Fatalf("display-name email err = %v, want code 40002", err)
	}
	if err := svc.SendCode(context.Background(), "alice@example.com\r\nBcc: evil@example.com"); appErrCode(err) != 40002 {
		t.Fatalf("header-injection email err = %v, want code 40002", err)
	}
	repo.byEmail["taken@example.com"] = &model.User{ID: 9, Email: "taken@example.com"}
	if err := svc.SendCode(context.Background(), "Taken@Example.com"); appErrCode(err) != 40003 {
		t.Fatalf("registered email err = %v, want code 40003", err)
	}
	if mailer.calls != 0 {
		t.Fatalf("no mail should be sent, calls = %d", mailer.calls)
	}
}

func TestSendCode_SMTPFailureReleasesThrottleAndCode(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{err: errors.New("smtp down")}
	svc, rdb := newTestAuthService(repo, mr, mailer)

	err := svc.SendCode(context.Background(), "bob@example.com")
	if appErrCode(err) != 50002 {
		t.Fatalf("err = %v (code %d), want 50002", err, appErrCode(err))
	}
	if mr.Exists("regcode:bob@example.com") || mr.Exists("regcode:throttle:bob@example.com") {
		t.Fatal("code and throttle keys should be released after send failure")
	}
	mailer.err = nil
	if err := svc.SendCode(context.Background(), "bob@example.com"); err != nil {
		t.Fatalf("retry SendCode: %v", err)
	}
	if _, err := rdb.Get(context.Background(), "regcode:bob@example.com").Result(); err != nil {
		t.Fatalf("code not stored on retry: %v", err)
	}
}

func TestRegisterByEmail_SuccessNormalizesEmail(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo, mr, mailer)

	if err := svc.SendCode(context.Background(), "Alice@Example.com"); err != nil {
		t.Fatalf("SendCode: %v", err)
	}
	code := mailer.lastCode(t)
	u, err := svc.RegisterByEmail(context.Background(), "alice", "ALICE@example.COM", "secret1", "Alice", code)
	if err != nil {
		t.Fatalf("RegisterByEmail: %v", err)
	}
	if u.Email != "alice@example.com" {
		t.Fatalf("email = %q, want lowercase normalized", u.Email)
	}
	if u.Nickname != "Alice" || u.Role != model.RoleUser {
		t.Fatalf("unexpected user: %+v", u)
	}
	if mr.Exists("regcode:alice@example.com") {
		t.Fatal("verification code should be consumed after success")
	}
	// 同一验证码不能重放
	if _, err := svc.RegisterByEmail(context.Background(), "alice2", "alice@example.com", "secret1", "", code); err == nil {
		t.Fatal("replaying consumed code should fail")
	}
}

func TestRegisterByEmail_AttemptLimitStopsBruteForce(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo, mr, mailer)

	if err := svc.SendCode(context.Background(), "carol@example.com"); err != nil {
		t.Fatalf("SendCode: %v", err)
	}
	code := mailer.lastCode(t)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < emailCodeMaxAttempts; i++ {
		_, err := svc.RegisterByEmail(context.Background(), "carol", "carol@example.com", "secret1", "", wrong)
		if appErrCode(err) != 40006 {
			t.Fatalf("attempt %d: err=%v code=%d, want 40006", i+1, err, appErrCode(err))
		}
	}
	// 第 6 次无论对错都被拒绝，且验证码被销毁
	_, err := svc.RegisterByEmail(context.Background(), "carol", "carol@example.com", "secret1", "", code)
	if appErrCode(err) != 40011 {
		t.Fatalf("after limit: err=%v code=%d, want 40011", err, appErrCode(err))
	}
	if mr.Exists("regcode:carol@example.com") {
		t.Fatal("code should be deleted once attempt limit exceeded")
	}
	if len(repo.users) != 0 {
		t.Fatal("no user should be created")
	}
}

func TestRegisterByEmail_ExistingEmailRejected(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	repo.byEmail["used@example.com"] = &model.User{ID: 3, Email: "used@example.com"}
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo, mr, mailer)
	// 直接写入验证码，模拟已通过 SendCode（例如邮箱在发送后被抢先注册）
	if err := svc.rdb.Set(context.Background(), "regcode:used@example.com", "123456", emailCodeTTL).Err(); err != nil {
		t.Fatal(err)
	}
	_, err := svc.RegisterByEmail(context.Background(), "newname", "USED@example.com", "secret1", "", "123456")
	if appErrCode(err) != 40003 {
		t.Fatalf("err = %v (code %d), want 40003", err, appErrCode(err))
	}
}

// lockedUserRepo 为并发测试提供线程安全包装
type lockedUserRepo struct {
	*stubUserRepo
	mu sync.Mutex
}

func (r *lockedUserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stubUserRepo.GetByUsername(ctx, username)
}

func (r *lockedUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stubUserRepo.GetByEmail(ctx, email)
}

func (r *lockedUserRepo) Create(ctx context.Context, tx *gorm.DB, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stubUserRepo.Create(ctx, tx, user)
}

func TestRegisterByEmail_ConcurrentConsumeOnlyOnce(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := &lockedUserRepo{stubUserRepo: newStubRepo()}
	mailer := &fakeMailer{}
	svc, _ := newTestAuthService(repo.stubUserRepo, mr, mailer)
	svc.userRepo = repo
	if err := svc.SendCode(context.Background(), "dave@example.com"); err != nil {
		t.Fatalf("SendCode: %v", err)
	}
	code := mailer.lastCode(t)

	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := "dave" + string(rune('a'+i))
			_, errs[i] = svc.RegisterByEmail(context.Background(), name, "dave@example.com", "secret1", "", code)
		}(i)
	}
	wg.Wait()
	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("success count = %d, want exactly 1 (errs=%v)", success, errs)
	}
}

func TestRegisterByEmail_Validation(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	svc, _ := newTestAuthService(repo, mr, &fakeMailer{})

	// 超过 bcrypt 72 字节上限
	if _, err := svc.RegisterByEmail(context.Background(), "longpass", "lp@example.com", strings.Repeat("a", 73), "", "123456"); appErrCode(err) != 40001 {
		t.Fatalf("long password err = %v (code %d), want 40001", err, appErrCode(err))
	}
	if _, err := svc.Register(context.Background(), "longpass", strings.Repeat("a", 73), ""); appErrCode(err) != 40001 {
		t.Fatalf("Register long password err = %v, want 40001", err)
	}
	if _, err := svc.Register(context.Background(), "   ", "secret1", ""); appErrCode(err) != 40004 {
		t.Fatalf("whitespace username err = %v, want 40004", err)
	}
	if _, err := svc.Register(context.Background(), "has space", "secret1", ""); appErrCode(err) != 40004 {
		t.Fatalf("username with space err = %v, want 40004", err)
	}
}

func TestLogin_IssuesTokenWithCurrentVersion(t *testing.T) {
	mr := miniredis.RunT(t)
	repo := newStubRepo()
	hash, _ := auth.HashPassword("secret1")
	u := &model.User{ID: 7, Username: "alice", PasswordHash: hash, Role: model.RoleMod}
	repo.users[7] = u
	repo.byUsername["alice"] = u
	svc, rdb := newTestAuthService(repo, mr, &fakeMailer{})

	if err := rdb.Set(context.Background(), "token_ver:7", 3, 0).Err(); err != nil {
		t.Fatal(err)
	}
	token, got, err := svc.Login(context.Background(), "alice", "secret1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if got.ID != 7 {
		t.Fatalf("user id = %d", got.ID)
	}
	claims, err := svc.jwtIssuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.TokenVersion != 3 {
		t.Fatalf("token version = %d, want 3", claims.TokenVersion)
	}
}
