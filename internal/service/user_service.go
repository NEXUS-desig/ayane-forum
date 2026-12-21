package service

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

// UserService 用户资料相关服务接口
type UserService interface {
	UpdateProfile(ctx context.Context, userID uint64, nickname string, avatarColor, signature *string) error
	UploadAvatar(ctx context.Context, userID uint64, avatar string) error
	ListAvatars(ctx context.Context, userID uint64) ([]*model.UserAvatar, error)
	UseAvatar(ctx context.Context, userID, avatarID uint64) error
	ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error
	GetProfile(ctx context.Context, userID uint64) (*model.User, error)
	UpdateRole(ctx context.Context, operatorID, targetID uint64, role int8) error
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
}

type userService struct {
	db       *gorm.DB
	userRepo repository.UserRepository
	rdb      *redis.Client
	logger   *slog.Logger
	audit    AuditService
}

// NewUserService 创建用户服务。rdb 可选，用于修改密码后递增令牌版本使旧 token 失效。
func NewUserService(db *gorm.DB, userRepo repository.UserRepository, rdb ...*redis.Client) UserService {
	var client *redis.Client
	if len(rdb) > 0 {
		client = rdb[0]
	}
	return &userService{db: db, userRepo: userRepo, rdb: client, logger: slog.Default()}
}

// SetAudit 注入审计服务
func (s *userService) SetAudit(audit AuditService) {
	s.audit = audit
}

func (s *userService) UpdateProfile(ctx context.Context, userID uint64, nickname string, avatarColor, signature *string) error {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		return apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(nickname) > 50 {
		return apperr.New(40001, 400, "昵称过长（最多 50 字）")
	}
	// 兼容前端：空字符串表示“不修改”；接受 #RGB / #RRGGBB（前端同样支持简写）
	if avatarColor != nil && *avatarColor != "" && !isValidUserColor(*avatarColor) {
		return apperr.New(40001, 400, "头像颜色格式错误，需为 #RGB 或 #RRGGBB")
	}
	if signature != nil && utf8.RuneCountInString(*signature) > 200 {
		return apperr.New(40001, 400, "签名过长（最多 200 字）")
	}
	cur, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return apperr.ErrInternal
	}
	if cur == nil {
		return apperr.ErrNotFound
	}
	// 未提交的字段保持原值，避免清空已有头像色/签名
	color := cur.AvatarColor
	if avatarColor != nil && *avatarColor != "" {
		color = *avatarColor
	}
	sig := cur.Signature
	if signature != nil {
		sig = *signature
	}
	if err := s.userRepo.UpdateProfile(ctx, userID, nickname, color, sig); err != nil {
		return apperr.ErrInternal
	}
	return nil
}

func (s *userService) UploadAvatar(ctx context.Context, userID uint64, avatar string) error {
	if avatar == "" {
		return apperr.ErrBadRequest
	}
	if err := s.userRepo.UpdateAvatar(ctx, userID, avatar); err != nil {
		return apperr.ErrInternal
	}
	// 同步入历史头像表（URL 重复时自动跳过）
	_ = s.userRepo.CreateAvatar(ctx, userID, avatar)
	return nil
}

// ListAvatars 返回当前用户的历史头像列表
func (s *userService) ListAvatars(ctx context.Context, userID uint64) ([]*model.UserAvatar, error) {
	return s.userRepo.ListAvatars(ctx, userID, 20)
}

// UseAvatar 选择某条历史头像作为当前头像（须校验归属）
func (s *userService) UseAvatar(ctx context.Context, userID, avatarID uint64) error {
	a, err := s.userRepo.GetAvatar(ctx, avatarID)
	if err != nil {
		return apperr.ErrInternal
	}
	if a == nil {
		return apperr.ErrNotFound
	}
	if a.UserID != userID {
		return apperr.ErrForbidden
	}
	if err := s.userRepo.UpdateAvatar(ctx, userID, a.Avatar); err != nil {
		return apperr.ErrInternal
	}
	return nil
}

func (s *userService) ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return apperr.ErrInternal
	}
	if user == nil {
		return apperr.ErrNotFound
	}
	if !auth.VerifyPassword(user.PasswordHash, oldPassword) {
		return apperr.New(40102, 400, "原密码错误")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return apperr.ErrInternal
	}
	if err := s.userRepo.UpdatePassword(ctx, userID, hash); err != nil {
		return apperr.ErrInternal
	}
	// 递增令牌版本：改密后所有旧 token（含当前 token）立即失效，需重新登录
	if s.rdb != nil {
		if _, err := repository.BumpTokenVersionWith(ctx, s.rdb, userID); err != nil {
			s.logger.Warn("bump token version failed", "error", err, "user_id", userID)
		}
	}
	return nil
}

// isValidUserColor 校验用户头像色：#RGB 或 #RRGGBB
func isValidUserColor(s string) bool {
	if len(s) != 4 && len(s) != 7 {
		return false
	}
	if s[0] != '#' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (s *userService) GetProfile(ctx context.Context, userID uint64) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if user == nil {
		return nil, apperr.ErrNotFound
	}
	// /profile 与资料更新响应仅返回本人，可包含 email
	user.Self = true
	return user, nil
}

// UpdateRole 仅管理员可操作，且不能修改自己的角色
func (s *userService) UpdateRole(ctx context.Context, operatorID, targetID uint64, role int8) error {
	operator, err := s.userRepo.GetByID(ctx, operatorID)
	if err != nil {
		return apperr.ErrInternal
	}
	if operator == nil || operator.Role < model.RoleAdmin {
		return apperr.ErrForbidden
	}
	if operatorID == targetID {
		return apperr.New(40301, 400, "不能修改自己的角色")
	}
	if role < model.RoleUser || role > model.RoleAdmin {
		return apperr.ErrBadRequest
	}
	target, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return apperr.ErrInternal
	}
	if target == nil {
		return apperr.ErrNotFound
	}
	oldRole := target.Role
	if err := s.userRepo.UpdateRole(ctx, targetID, role); err != nil {
		return apperr.ErrInternal
	}
	// 落审计：detail 记录角色变更前后
	if s.audit != nil {
		s.audit.LogAsync(
			operatorID,
			model.AuditActionUserRole,
			model.AuditTargetUser,
			targetID,
			toJSON(map[string]interface{}{
				"old_role": oldRole,
				"new_role": role,
				"username": target.Username,
			}),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}
