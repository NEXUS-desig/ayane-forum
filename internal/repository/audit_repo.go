package repository

import (
	"context"

	"gorm.io/gorm"

	"forum/internal/model"
)

// AuditRepository 审计日志数据访问
type AuditRepository interface {
	Create(ctx context.Context, log *model.AuditLog) error
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.AuditLog, int64, error)
	ListByTarget(ctx context.Context, targetType string, targetID uint64, page, size int) ([]*model.AuditLog, int64, error)
}

type auditRepository struct {
	db *gorm.DB
}

// NewAuditRepository 创建审计日志仓库
func NewAuditRepository(db *gorm.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(ctx context.Context, log *model.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *auditRepository) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.AuditLog, int64, error) {
	var list []*model.AuditLog
	var total int64
	q := r.db.WithContext(ctx).Model(&model.AuditLog{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *auditRepository) ListByTarget(ctx context.Context, targetType string, targetID uint64, page, size int) ([]*model.AuditLog, int64, error) {
	var list []*model.AuditLog
	var total int64
	q := r.db.WithContext(ctx).Model(&model.AuditLog{}).
		Where("target_type = ? AND target_id = ?", targetType, targetID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
