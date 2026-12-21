package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
)

// PostRepository 帖子数据访问接口
type PostRepository interface {
	Create(ctx context.Context, tx *gorm.DB, post *model.Post) error
	GetByID(ctx context.Context, id uint64) (*model.Post, error)
	Update(ctx context.Context, id uint64, title, content string) error
	Delete(ctx context.Context, tx *gorm.DB, id uint64) error
	ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error)
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
	// ListLatest 全站最新帖子（按最后回复时间倒序）
	ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error)
	UpdateReplyMeta(ctx context.Context, tx *gorm.DB, postID, userID uint64, t time.Time) error
	// DecrementReplyCount 减少回复数（不低于 0），删除评论时调用
	DecrementReplyCount(ctx context.Context, tx *gorm.DB, postID uint64, delta int) error
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error
	UpdateStatus(ctx context.Context, id uint64, status int8) error
}

type postRepository struct {
	db *gorm.DB
}

// NewPostRepository 创建帖子仓库
func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, tx *gorm.DB, post *model.Post) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(post).Error
}

func (r *postRepository) GetByID(ctx context.Context, id uint64) (*model.Post, error) {
	var p model.Post
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) Update(ctx context.Context, id uint64, title, content string) error {
	return r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		Updates(map[string]interface{}{"title": title, "content": content}).Error
}

func (r *postRepository) Delete(ctx context.Context, tx *gorm.DB, id uint64) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Delete(&model.Post{}, id).Error
}

func (r *postRepository) ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{}).Where("category_id = ?", catID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("last_reply_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("last_reply_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) UpdateReplyMeta(ctx context.Context, tx *gorm.DB, postID, userID uint64, t time.Time) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).
		Updates(map[string]interface{}{
			"reply_count":        gorm.Expr("reply_count + ?", 1),
			"last_reply_at":      t,
			"last_reply_user_id": userID,
		}).Error
}

func (r *postRepository) DecrementReplyCount(ctx context.Context, tx *gorm.DB, postID uint64, delta int) error {
	if delta <= 0 {
		return nil
	}
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).
		UpdateColumn("reply_count", gorm.Expr("CASE WHEN reply_count - ? < 0 THEN 0 ELSE reply_count - ? END", delta, delta)).Error
}

func (r *postRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr("CASE WHEN "+field+" + ? < 0 THEN 0 ELSE "+field+" + ? END", delta, delta)).Error
}

func (r *postRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	// 不依据 RowsAffected 判断存在性：MySQL 在“值未变化”时 affected rows 也为 0
	return r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		Update("status", status).Error
}
