package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
)

// NotificationRepository 通知数据访问层
type NotificationRepository interface {
	Create(ctx context.Context, n *model.Notification) error
	CreateInBatches(ctx context.Context, list []*model.Notification) error
	GetByID(ctx context.Context, id uint64) (*model.Notification, error)
	ListUnread(ctx context.Context, userID uint64, page, size int) ([]*model.Notification, int64, error)
	MarkRead(ctx context.Context, id, userID uint64) error
	MarkAllRead(ctx context.Context, userID uint64) error
	CountUnread(ctx context.Context, userID uint64) (int64, error)
	DeleteOldRead(ctx context.Context, before time.Time) (int64, error)
}

type notificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(ctx context.Context, n *model.Notification) error {
	return r.db.WithContext(ctx).Create(n).Error
}

// CreateInBatches 批量插入通知，每批 100 条
func (r *notificationRepository) CreateInBatches(ctx context.Context, list []*model.Notification) error {
	if len(list) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(list, 100).Error
}

func (r *notificationRepository) GetByID(ctx context.Context, id uint64) (*model.Notification, error) {
	var n model.Notification
	if err := r.db.WithContext(ctx).First(&n, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &n, nil
}

// ListUnread 查询用户未读通知，按 created_at DESC 分页
func (r *notificationRepository) ListUnread(ctx context.Context, userID uint64, page, size int) ([]*model.Notification, int64, error) {
	var list []*model.Notification
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Notification{}).Where("user_id = ? AND `read` = ?", userID, false)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// MarkRead 标记单条通知已读，WHERE 带 user_id 防越权
func (r *notificationRepository) MarkRead(ctx context.Context, id, userID uint64) error {
	return r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("`read`", true).Error
}

func (r *notificationRepository) MarkAllRead(ctx context.Context, userID uint64) error {
	return r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("user_id = ? AND `read` = ?", userID, false).
		Update("`read`", true).Error
}

func (r *notificationRepository) CountUnread(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("user_id = ? AND `read` = ?", userID, false).
		Count(&count).Error
	return count, err
}

// DeleteOldRead 删除已读且早于 before 的通知，返回删除行数
func (r *notificationRepository) DeleteOldRead(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("`read` = ? AND created_at < ?", true, before).
		Delete(&model.Notification{})
	return res.RowsAffected, res.Error
}
