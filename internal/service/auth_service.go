package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

// AuthService 认证服务接口
type AuthService interface {
	Register(ctx context.Context, username, password, nickname string) (*model.User, error)
	Login(ctx context.Context, username, password string) (token string, user *model.User, err error)
}

type authService struct {
	db        *gorm.DB
	userRepo  repository.UserRepository
	jwtIssuer *auth.JWTIssuer
	logger    *slog.Logger
}

// NewAuthService 创建认证服务
func NewAuthService(db *gorm.DB, userRepo repository.UserRepository, jwtIssuer *auth.JWTIssuer) AuthService {
	return &authService{
		db:        db,
		userRepo:  userRepo,
		jwtIssuer: jwtIssuer,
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
