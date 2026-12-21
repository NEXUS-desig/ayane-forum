package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// SubscriptionRepository 同时承载 category_subscriptions 与 post_subscriptions 两套方法。
// SubscribePost 幂等：Plan 3（发帖）/ Plan 4（评论）在事务内调用实现自动订阅；
// GetSubscribers 供 Plan 6 通知系统按帖子取订阅者列表。
type SubscriptionRepository interface {
	// 版块订阅
	SubscribeCategory(ctx context.Context, tx *gorm.DB, userID, categoryID uint64) (bool, error)
	UnsubscribeCategory(ctx context.Context, userID, categoryID uint64) (bool, error)
	IsCategorySubscribed(ctx context.Context, userID, categoryID uint64) (bool, error)
	ListSubscribedCategories(ctx context.Context, userID uint64) ([]uint64, error)

	// 帖子订阅
	// SubscribePost 订阅帖子，幂等。返回 inserted=true 表示本次新插入。
	SubscribePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error)
	UnsubscribePost(ctx context.Context, userID, postID uint64) (bool, error)
	IsPostSubscribed(ctx context.Context, userID, postID uint64) (bool, error)
	// GetSubscribers 返回订阅某帖子的所有用户 ID（供 Plan 6 通知系统使用）
	GetSubscribers(ctx context.Context, postID uint64) ([]uint64, error)
	// ListSubscribedPosts 返回用户订阅的帖子列表（JOIN posts，按订阅时间倒序）
	ListSubscribedPosts(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
}

type subscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) SubscribeCategory(ctx context.Context, tx *gorm.DB, userID, categoryID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	cs := model.CategorySubscription{UserID: userID, CategoryID: categoryID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&cs)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *subscriptionRepository) UnsubscribeCategory(ctx context.Context, userID, categoryID uint64) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("user_id = ? AND category_id = ?", userID, categoryID).
		Delete(&model.CategorySubscription{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *subscriptionRepository) IsCategorySubscribed(ctx context.Context, userID, categoryID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.CategorySubscription{}).
		Where("user_id = ? AND category_id = ?", userID, categoryID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *subscriptionRepository) ListSubscribedCategories(ctx context.Context, userID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.CategorySubscription{}).
		Where("user_id = ?", userID).Pluck("category_id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *subscriptionRepository) SubscribePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	ps := model.PostSubscription{UserID: userID, PostID: postID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&ps)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *subscriptionRepository) UnsubscribePost(ctx context.Context, userID, postID uint64) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&model.PostSubscription{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *subscriptionRepository) IsPostSubscribed(ctx context.Context, userID, postID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.PostSubscription{}).
		Where("user_id = ? AND post_id = ?", userID, postID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetSubscribers 返回订阅某帖子的所有用户 ID，包含帖子作者（作者发帖时自动订阅）
func (r *subscriptionRepository) GetSubscribers(ctx context.Context, postID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.PostSubscription{}).
		Where("post_id = ?", postID).Pluck("user_id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// ListSubscribedPosts 用 JOIN posts 一次查询返回完整帖子对象，避免 N+1。
// 软删除的帖子（posts.deleted_at IS NULL）不返回。
// 注意：用 Raw + Scan 而非 Table + Find，避免 GORM 基于 Post 模型自动追加
// 软删除条件到 post_subscriptions 表（该表无 deleted_at 字段）导致 SQL 错误。
func (r *subscriptionRepository) ListSubscribedPosts(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	var total int64
	// 总数与列表口径一致：排除已软删除的帖子
	if err := r.db.WithContext(ctx).Table("post_subscriptions").
		Joins("JOIN posts ON posts.id = post_subscriptions.post_id AND posts.deleted_at IS NULL").
		Where("post_subscriptions.user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.Post
	err := r.db.WithContext(ctx).
		Raw(`SELECT posts.* FROM post_subscriptions
		     JOIN posts ON posts.id = post_subscriptions.post_id
		     WHERE post_subscriptions.user_id = ? AND posts.deleted_at IS NULL
		     ORDER BY post_subscriptions.created_at DESC
		     LIMIT ? OFFSET ?`, userID, size, (page-1)*size).
		Scan(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
