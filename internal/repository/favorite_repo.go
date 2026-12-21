package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

type FavoriteRepository interface {
	// Favorite 收藏帖子，幂等。返回 inserted=true 表示本次新插入。
	Favorite(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error)
	// Unfavorite 取消收藏，幂等。返回 deleted=true 表示本次实际删除。
	Unfavorite(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error)
	IsFavorited(ctx context.Context, userID, postID uint64) (bool, error)
	// ListByUser 返回用户收藏的帖子列表（JOIN posts，按收藏时间倒序）
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
}

type favoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) FavoriteRepository {
	return &favoriteRepository{db: db}
}

func (r *favoriteRepository) Favorite(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	pf := model.PostFavorite{UserID: userID, PostID: postID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&pf)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *favoriteRepository) Unfavorite(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&model.PostFavorite{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *favoriteRepository) IsFavorited(ctx context.Context, userID, postID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.PostFavorite{}).
		Where("user_id = ? AND post_id = ?", userID, postID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListByUser 用 JOIN posts 一次查询返回完整帖子对象，避免 N+1。
// 软删除的帖子（posts.deleted_at IS NULL）不返回。
func (r *favoriteRepository) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	var total int64
	// 总数与列表口径一致：排除已软删除的帖子
	if err := r.db.WithContext(ctx).Table("post_favorites").
		Joins("JOIN posts ON posts.id = post_favorites.post_id AND posts.deleted_at IS NULL").
		Where("post_favorites.user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.Post
	err := r.db.WithContext(ctx).
		Raw(`SELECT posts.* FROM post_favorites
		     JOIN posts ON posts.id = post_favorites.post_id
		     WHERE post_favorites.user_id = ? AND posts.deleted_at IS NULL
		     ORDER BY post_favorites.created_at DESC
		     LIMIT ? OFFSET ?`, userID, size, (page-1)*size).
		Scan(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
