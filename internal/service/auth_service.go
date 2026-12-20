package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/mail"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	"forum/pkg/email"
	apperr "forum/pkg/errors"
)

// AuthService 认证服务接口
type AuthService interface {
	Register(ctx context.Context, username, password, nickname string) (*model.User, error)
	RegisterByEmail(ctx context.Context, username, email, password, nickname, code string) (*model.User, error)
	Login(ctx context.Context, username, password string) (token string, user *model.User, err error)
	SendCode(ctx context.Context, emailAddr string) error
}

type authService struct {
	db        *gorm.DB
	userRepo  repository.UserRepository
	jwtIssuer *auth.JWTIssuer
	rdb       *redis.Client
	mailer    *email.Sender
	logger    *slog.Logger
}

// NewAuthService 创建认证服务。mailer 可为 nil（未配置 SMTP 时降级，SendCode 返回错误）。
func NewAuthService(db *gorm.DB, userRepo repository.UserRepository, jwtIssuer *auth.JWTIssuer, rdb *redis.Client, mailer *email.Sender) AuthService {
	return &authService{
		db:        db,
		userRepo:  userRepo,
		jwtIssuer: jwtIssuer,
		rdb:       rdb,
		mailer:    mailer,
		logger:    slog.Default(),
	}
}

func (s *authService) Register(ctx context.Context, username, password, nickname string) (*model.User, error) {
	if username == "" || password == "" {
		return nil, apperr.ErrBadRequest
	}
	if len(password) < 6 {
		return nil, apperr.New(40001, 400, "密码至少 6 位")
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
	if nickname == "" {
		nickname = username
	}
	user := &model.User{
		Username:     username,
		PasswordHash: hash,
		Nickname:     nickname,
		AvatarColor:  randomColor(),
		Role:         model.RoleUser,
	}
	if err := s.userRepo.Create(ctx, nil, user); err != nil {
		return nil, apperr.ErrInternal
	}
	return user, nil
}

// SendCode 向邮箱发送 6 位数字验证码，10 分钟内有效。同一邮箱 60 秒内不可重复发送。
func (s *authService) SendCode(ctx context.Context, emailAddr string) error {
	if s.mailer == nil {
		return apperr.New(50001, 500, "邮件服务未配置")
	}
	if !isValidEmail(emailAddr) {
		return apperr.New(40002, 400, "邮箱格式不正确")
	}

	// 频率限制：60 秒内不可重复发送
	throttleKey := "regcode:throttle:" + emailAddr
	if set, err := s.rdb.SetNX(ctx, throttleKey, 1, 60*time.Second).Result(); err == nil && !set {
		return apperr.New(42901, 429, "验证码已发送，请 60 秒后重试")
	}

	// 检查邮箱是否已注册
	if u, err := s.userRepo.GetByEmail(ctx, emailAddr); err != nil {
		return apperr.ErrInternal
	} else if u != nil {
		return apperr.New(40003, 400, "该邮箱已被注册")
	}

	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	codeKey := "regcode:" + emailAddr
	if err := s.rdb.Set(ctx, codeKey, code, 10*time.Minute).Err(); err != nil {
		s.logger.Error("redis set code failed", "error", err)
		return apperr.ErrInternal
	}

	subject := "【玩家交流论坛】邮箱验证码"
	body := fmt.Sprintf("你的注册验证码是：%s\n\n该验证码 10 分钟内有效。如果不是你本人操作，请忽略此邮件。", code)
	if err := s.mailer.Send([]string{emailAddr}, subject, body); err != nil {
		s.logger.Error("send email failed", "error", err, "to", emailAddr)
		return apperr.New(50002, 500, "邮件发送失败")
	}
	return nil
}

// RegisterByEmail 邮箱验证码注册
func (s *authService) RegisterByEmail(ctx context.Context, username, emailAddr, password, nickname, code string) (*model.User, error) {
	if username == "" || password == "" || emailAddr == "" || code == "" {
		return nil, apperr.ErrBadRequest
	}
	if len(password) < 6 {
		return nil, apperr.New(40001, 400, "密码至少 6 位")
	}
	if len(username) < 3 || len(username) > 50 {
		return nil, apperr.New(40004, 400, "用户名长度需 3-50")
	}
	if !isValidEmail(emailAddr) {
		return nil, apperr.New(40002, 400, "邮箱格式不正确")
	}

	// 校验验证码
	codeKey := "regcode:" + emailAddr
	stored, err := s.rdb.Get(ctx, codeKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, apperr.New(40005, 400, "验证码已过期，请重新获取")
		}
		return nil, apperr.ErrInternal
	}
	if stored != code {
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
	if nickname == "" {
		nickname = username
	}
	user := &model.User{
		Username:     username,
		Email:        emailAddr,
		PasswordHash: hash,
		Nickname:     nickname,
		AvatarColor:  randomColor(),
		Role:         model.RoleUser,
	}
	if err := s.userRepo.Create(ctx, nil, user); err != nil {
		return nil, apperr.ErrInternal
	}

	// 注册成功，删除验证码
	_ = s.rdb.Del(ctx, codeKey).Err()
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
	token, err := s.jwtIssuer.Issue(user.ID, user.Role)
	if err != nil {
		return "", nil, apperr.ErrInternal
	}
	return token, user, nil
}

// randomColor 生成随机 #RRGGBB 纯色作为默认头像
func randomColor() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("#%02X%02X%02X", r.Intn(256), r.Intn(256), r.Intn(256))
}

// isValidEmail 简单邮箱格式校验
func isValidEmail(addr string) bool {
	addr = strings.TrimSpace(strings.ToLower(addr))
	if addr == "" || len(addr) > 100 {
		return false
	}
	_, err := mail.ParseAddress(addr)
	return err == nil
}
