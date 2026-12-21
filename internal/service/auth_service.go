package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	"forum/pkg/email"
	apperr "forum/pkg/errors"
)

const (
	emailCodeTTL          = 10 * time.Minute
	emailCodeSendInterval = 60 * time.Second
	emailCodeMaxAttempts  = 5
	emailCodeDailyLimit   = 10
	emailCodeLen          = 6
	minPasswordLen        = 6
	maxPasswordBytes      = 72 // bcrypt 最大输入长度
	maxUsernameLen        = 50
	minUsernameLen        = 3
)

// consumeCodeScript 原子地比较并删除验证码，防止并发重复使用同一验证码。
var consumeCodeScript = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
	return redis.call('DEL', KEYS[1])
end
return 0
`)

// AuthService 认证服务接口
type AuthService interface {
	Register(ctx context.Context, username, password, nickname string) (*model.User, error)
	RegisterByEmail(ctx context.Context, username, email, password, nickname, code string) (*model.User, error)
	Login(ctx context.Context, username, password string) (token string, user *model.User, err error)
	SendCode(ctx context.Context, emailAddr string) error
}

// mailSender 抽象邮件发送，便于测试注入
type mailSender interface {
	Send(to []string, subject, body string) error
}

type authService struct {
	db        *gorm.DB
	userRepo  repository.UserRepository
	jwtIssuer *auth.JWTIssuer
	rdb       *redis.Client
	mailer    mailSender
	logger    *slog.Logger
}

// NewAuthService 创建认证服务。mailer 可为 nil（未配置 SMTP 时降级，SendCode 返回错误）。
func NewAuthService(db *gorm.DB, userRepo repository.UserRepository, jwtIssuer *auth.JWTIssuer, rdb *redis.Client, mailer *email.Sender) AuthService {
	var ms mailSender
	if mailer != nil {
		ms = mailer
	}
	return &authService{
		db:        db,
		userRepo:  userRepo,
		jwtIssuer: jwtIssuer,
		rdb:       rdb,
		mailer:    ms,
		logger:    slog.Default(),
	}
}

// validateUsername 校验用户名：去空白后非空、3-50 字节、不含空白与控制字符
func validateUsername(username string) error {
	if strings.TrimSpace(username) == "" || strings.ContainsAny(username, " \t\r\n") {
		return apperr.New(40004, 400, "用户名不能包含空白字符")
	}
	if len(username) < minUsernameLen || len(username) > maxUsernameLen {
		return apperr.New(40004, 400, "用户名长度需 3-50")
	}
	for _, r := range username {
		if r < 0x20 || r == 0x7f {
			return apperr.New(40004, 400, "用户名包含非法字符")
		}
	}
	return nil
}

// validatePassword 校验密码：6 位以上、不超过 bcrypt 72 字节上限
func validatePassword(password string) error {
	if len(password) < minPasswordLen {
		return apperr.New(40001, 400, "密码至少 6 位")
	}
	if len(password) > maxPasswordBytes {
		return apperr.New(40001, 400, "密码过长（最多 72 字节）")
	}
	return nil
}

// normalizeNickname 默认昵称回退到用户名，并限制长度
func normalizeNickname(nickname, username string) (string, error) {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		nickname = username
	}
	if utf8.RuneCountInString(nickname) > 50 {
		return "", apperr.New(40004, 400, "昵称过长（最多 50 字）")
	}
	return nickname, nil
}

func (s *authService) Register(ctx context.Context, username, password, nickname string) (*model.User, error) {
	if username == "" || password == "" {
		return nil, apperr.ErrBadRequest
	}
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	nick, err := normalizeNickname(nickname, username)
	if err != nil {
		return nil, err
	}
	// 检查重名
	existing, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if existing != nil {
		return nil, apperr.ErrConflict
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	user := &model.User{
		Username:     username,
		PasswordHash: hash,
		Nickname:     nick,
		AvatarColor:  randomColor(),
		Role:         model.RoleUser,
	}
	if err := s.userRepo.Create(ctx, nil, user); err != nil {
		// 并发注册时唯一索引兜底，转为冲突错误而非 500
		if u, e := s.userRepo.GetByUsername(ctx, username); e == nil && u != nil {
			return nil, apperr.ErrConflict
		}
		return nil, apperr.ErrInternal
	}
	user.Self = true // 注册响应返回本人信息，可包含 email
	return user, nil
}

// SendCode 向邮箱发送 6 位数字验证码，10 分钟内有效。同一邮箱 60 秒内不可重复发送。
func (s *authService) SendCode(ctx context.Context, emailAddr string) error {
	if s.mailer == nil {
		return apperr.New(50001, 500, "邮件服务未配置")
	}
	emailAddr = normalizeEmail(emailAddr)
	if !isValidEmail(emailAddr) {
		return apperr.New(40002, 400, "邮箱格式不正确")
	}
	if s.rdb == nil {
		return apperr.ErrInternal
	}

	// 频率限制：60 秒内不可重复发送（Redis 故障时拒绝，避免绕过限流）
	throttleKey := "regcode:throttle:" + emailAddr
	set, err := s.rdb.SetNX(ctx, throttleKey, 1, emailCodeSendInterval).Result()
	if err != nil {
		s.logger.Error("send code throttle check failed", "error", err)
		return apperr.ErrInternal
	}
	if !set {
		return apperr.New(42901, 429, "验证码已发送，请 60 秒后重试")
	}

	// 检查邮箱是否已注册
	if u, err := s.userRepo.GetByEmail(ctx, emailAddr); err != nil {
		return apperr.ErrInternal
	} else if u != nil {
		return apperr.New(40003, 400, "该邮箱已被注册")
	}

	code, err := randomNumericCode(emailCodeLen)
	if err != nil {
		s.logger.Error("generate verification code failed", "error", err)
		return apperr.ErrInternal
	}
	codeKey := "regcode:" + emailAddr
	attemptKey := "regcode:attempts:" + emailAddr
	if err := s.rdb.Set(ctx, codeKey, code, emailCodeTTL).Err(); err != nil {
		s.logger.Error("store verification code failed", "error", err)
		return apperr.ErrInternal
	}
	_ = s.rdb.Del(ctx, attemptKey).Err()

	// 每个邮箱每日发送上限，防止验证码邮件轰炸（发送失败不计入配额）
	dailyKey := "regcode:daily:" + emailAddr
	daily, err := s.rdb.Get(ctx, dailyKey).Int64()
	if err != nil && err != redis.Nil {
		s.logger.Error("check daily code limit failed", "error", err)
		return apperr.ErrInternal
	}
	if daily >= emailCodeDailyLimit {
		_ = s.rdb.Del(ctx, codeKey).Err()
		return apperr.New(42902, 429, "该邮箱今日验证码发送次数过多，请明天再试")
	}

	body := fmt.Sprintf("您的绫音交流论坛注册验证码是：%s，%d 分钟内有效。如非本人操作请忽略本邮件。", code, int(emailCodeTTL.Minutes()))
	if err := s.mailer.Send([]string{emailAddr}, "绫音交流论坛注册验证码", body); err != nil {
		s.logger.Error("send verification email failed", "error", err)
		// 发送失败则释放验证码与节流，允许用户立即重试
		_ = s.rdb.Del(ctx, codeKey, throttleKey).Err()
		return apperr.New(50002, 500, "验证码发送失败，请稍后重试")
	}
	// 仅在发送成功后计数；60 秒节流保证同一邮箱串行执行，无并发竞态
	if n, err := s.rdb.Incr(ctx, dailyKey).Result(); err != nil {
		s.logger.Warn("incr daily code counter failed", "error", err)
	} else if n == 1 {
		_ = s.rdb.Expire(ctx, dailyKey, 24*time.Hour).Err()
	}
	return nil
}

// RegisterByEmail 邮箱验证码注册
func (s *authService) RegisterByEmail(ctx context.Context, username, emailAddr, password, nickname, code string) (*model.User, error) {
	if username == "" || password == "" || emailAddr == "" || code == "" {
		return nil, apperr.ErrBadRequest
	}
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	emailAddr = normalizeEmail(emailAddr)
	if !isValidEmail(emailAddr) {
		return nil, apperr.New(40002, 400, "邮箱格式不正确")
	}
	if len(code) != emailCodeLen {
		return nil, apperr.New(40006, 400, "验证码错误")
	}
	if s.rdb == nil {
		return nil, apperr.ErrInternal
	}
	nick, err := normalizeNickname(nickname, username)
	if err != nil {
		return nil, err
	}

	// 校验验证码（带失败次数限制，防 6 位数字爆破）
	codeKey := "regcode:" + emailAddr
	attemptKey := "regcode:attempts:" + emailAddr
	attempts, err := s.rdb.Incr(ctx, attemptKey).Result()
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if attempts == 1 {
		_ = s.rdb.Expire(ctx, attemptKey, emailCodeTTL).Err()
	}
	if attempts > emailCodeMaxAttempts {
		_ = s.rdb.Del(ctx, codeKey).Err()
		return nil, apperr.New(40011, 429, "验证码错误次数过多，请重新获取")
	}
	stored, err := s.rdb.Get(ctx, codeKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, apperr.New(40005, 400, "验证码已过期，请重新获取")
		}
		return nil, apperr.ErrInternal
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(code)) != 1 {
		return nil, apperr.New(40006, 400, "验证码错误")
	}

	// 检查用户名和邮箱是否已存在
	if u, err := s.userRepo.GetByUsername(ctx, username); err != nil {
		return nil, apperr.ErrInternal
	} else if u != nil {
		return nil, apperr.New(40007, 400, "用户名已被占用")
	}
	if u, err := s.userRepo.GetByEmail(ctx, emailAddr); err != nil {
		return nil, apperr.ErrInternal
	} else if u != nil {
		return nil, apperr.New(40003, 400, "该邮箱已被注册")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	// 原子消费验证码：并发请求只有一个能成功
	consumed, err := consumeCodeScript.Run(ctx, s.rdb, []string{codeKey}, code).Int()
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if consumed == 0 {
		return nil, apperr.New(40005, 400, "验证码已失效，请重新获取")
	}
	_ = s.rdb.Del(ctx, attemptKey).Err()

	user := &model.User{
		Username:     username,
		Email:        emailAddr,
		PasswordHash: hash,
		Nickname:     nick,
		AvatarColor:  randomColor(),
		Role:         model.RoleUser,
	}
	if err := s.userRepo.Create(ctx, nil, user); err != nil {
		if u, e := s.userRepo.GetByUsername(ctx, username); e == nil && u != nil {
			return nil, apperr.New(40007, 400, "用户名已被占用")
		}
		if u, e := s.userRepo.GetByEmail(ctx, emailAddr); e == nil && u != nil {
			return nil, apperr.New(40003, 400, "该邮箱已被注册")
		}
		return nil, apperr.ErrInternal
	}
	user.Self = true // 注册响应返回本人信息，可包含 email
	return user, nil
}

func (s *authService) Login(ctx context.Context, username, password string) (string, *model.User, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", nil, apperr.ErrInternal
	}
	if user == nil {
		return "", nil, apperr.New(40101, 401, "用户名或密码错误")
	}
	if !auth.VerifyPassword(user.PasswordHash, password) {
		return "", nil, apperr.New(40101, 401, "用户名或密码错误")
	}
	if s.jwtIssuer == nil {
		return "", nil, apperr.ErrInternal
	}
	ver, err := repository.GetTokenVersion(ctx, s.rdb, user.ID)
	if err != nil {
		s.logger.Error("get token version failed", "error", err)
		return "", nil, apperr.ErrInternal
	}
	token, err := s.jwtIssuer.IssueWithVersion(user.ID, user.Role, ver)
	if err != nil {
		return "", nil, apperr.ErrInternal
	}
	user.Self = true // 登录响应返回本人信息，可包含 email
	return token, user, nil
}

// randomNumericCode 使用 crypto/rand 生成 n 位数字验证码
func randomNumericCode(n int) (string, error) {
	if n <= 0 {
		return "", fmt.Errorf("invalid code length")
	}
	digits := make([]byte, n)
	const limit = 250 // 250 是 10 的整数倍，拒绝采样避免取模偏差
	b := make([]byte, 1)
	for i := 0; i < n; {
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		if int(b[0]) >= limit {
			continue
		}
		digits[i] = '0' + (b[0] % 10)
		i++
	}
	return string(digits), nil
}

// randomColor 生成随机 #RRGGBB 纯色作为默认头像
func randomColor() string {
	var buf [3]byte
	_, _ = rand.Read(buf[:])
	return fmt.Sprintf("#%02X%02X%02X", buf[0], buf[1], buf[2])
}

// normalizeEmail 统一邮箱为小写去空白，避免大小写绕过限流或重复注册
func normalizeEmail(addr string) string {
	return strings.ToLower(strings.TrimSpace(addr))
}

// isValidEmail 邮箱格式校验：拒绝 "Name <a@b.com>" 形式的显示名与换行注入
func isValidEmail(addr string) bool {
	if addr == "" || len(addr) > 100 {
		return false
	}
	if strings.ContainsAny(addr, "\r\n\t ") {
		return false
	}
	parsed, err := mail.ParseAddress(addr)
	if err != nil {
		return false
	}
	return parsed.Address == addr && strings.Contains(addr, "@")
}
