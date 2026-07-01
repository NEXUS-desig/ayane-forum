package service

import (
	"context"
	"log/slog"
	"time"

	"forum/internal/repository"
)

// CleanupService 定时清理已读通知，保留 90 天
type CleanupService struct {
	notifyRepo repository.NotificationRepository
	logger     *slog.Logger
	interval   time.Duration
	retention  time.Duration
}

// NewCleanupService 创建清理服务，默认每 24 小时执行一次，保留 90 天
func NewCleanupService(notifyRepo repository.NotificationRepository) *CleanupService {
	return &CleanupService{
		notifyRepo: notifyRepo,
		logger:     slog.Default(),
		interval:   24 * time.Hour,
		retention:  90 * 24 * time.Hour,
	}
}

// Start 启动定时清理协程，ctx 取消时退出
func (s *CleanupService) Start(ctx context.Context) {
	s.logger.Info("notification cleanup started", "interval", s.interval, "retention", s.retention)
	go func() {
		// 启动时先执行一次
		s.runOnce(ctx)
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				s.logger.Info("notification cleanup stopped")
				return
			case <-ticker.C:
				s.runOnce(ctx)
			}
		}
	}()
}

// runOnce 执行一次清理：删除已读且早于 retention 的通知
func (s *CleanupService) runOnce(ctx context.Context) {
	before := time.Now().Add(-s.retention)
	affected, err := s.notifyRepo.DeleteOldRead(ctx, before)
	if err != nil {
		s.logger.Error("cleanup old notifications failed", "error", err)
		return
	}
	if affected > 0 {
		s.logger.Info("cleanup old notifications done", "deleted", affected)
	}
}
