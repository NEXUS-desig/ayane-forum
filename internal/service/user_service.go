package service

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

// UserService 用户资料相关服务接口
type UserService interface {
	UpdateProfile(ctx context.Context, userID uint64, nickname, avatarColor, signature string) error
	ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error
	GetProfile(ctx context.Context, userID uint64) (*model.User, error)
	UpdateRole(ctx context.Context, operatorID, targetID uint64, role int8) error
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
}

type userService struct {
	db       *gorm.DB
	userRepo repository.UserRepository
	logger   *slog.Logger
	audit    AuditService
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, userRepo repository.UserRepository) UserService {
	return &userService{db: db, userRepo: userRepo, logger: slog.Default()}
}

// SetAudit 注入审计服务
func (s *userService) SetAudit(audit AuditService) {
	s.audit = audit
}

func (s *userService) UpdateProfile(ctx context.Context, userID uint64, nickname, avatarColor, signature string) error {
	if nickname == "" {
		return apperr.ErrBadRequest
	}
	return s.userRepo.UpdateProfile(ctx, userID, nickname, avatarColor, signature)
}

func (s *userService) ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return apperr.New(40001, 400, "密码至少 6 位")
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
	return s.userRepo.UpdatePassword(ctx, userID, hash)
}

func (s *userService) GetProfile(ctx context.Context, userID uint64) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if user == nil {
		return nil, apperr.ErrNotFound
	}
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
