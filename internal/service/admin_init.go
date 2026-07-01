package service

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/config"
	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
)

// InitAdmin 在服务启动时检查 users 表，若配置的管理员账号不存在则创建。
func InitAdmin(ctx context.Context, db *gorm.DB, cfg config.AdminConfig) error {
	logger := slog.Default()
	userRepo := repository.NewUserRepository(db)

	existing, err := userRepo.GetByUsername(ctx, cfg.Username)
	if err != nil {
		return err
	}
	if existing != nil {
		logger.Info("admin account exists, skip init", "username", cfg.Username)
		return nil
	}

	hash, err := auth.HashPassword(cfg.Password)
	if err != nil {
		return err
	}
	admin := &model.User{
		Username:     cfg.Username,
		PasswordHash: hash,
		Nickname:     "管理员",
		AvatarColor:  "#4A90E2",
		Role:         model.RoleAdmin,
	}
	if err := userRepo.Create(ctx, nil, admin); err != nil {
		return err
	}
	logger.Info("admin account created", "username", cfg.Username, "id", admin.ID)
	return nil
}
