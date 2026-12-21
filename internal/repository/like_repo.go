package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// LikeRepository 同时承载 post_likes 与 comment_likes 两套方法。
// 所有写入方法幂等：用 OnConflict DoNothing 实现 INSERT IGNORE，
// 返回 affected=true 表示本次实际新插入/删除了一行，调用方据此决定是否调整冗余计数。
type LikeRepository interface {
	// LikePost 点赞帖子，幂等。返回 inserted=true 表示本次新插入。
	LikePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error)
	// UnlikePost 取消点赞帖子，幂等。返回 deleted=true 表示本次实际删除。
	UnlikePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error)
	IsPostLiked(ctx context.Context, userID, postID uint64) (bool, error)

	// LikeComment 点赞评论，幂等。
	LikeComment(ctx context.Context, tx *gorm.DB, userID, commentID uint64) (bool, error)
	// UnlikeComment 取消点赞评论，幂等。
	UnlikeComment(ctx context.Context, tx *gorm.DB, userID, commentID uint64) (bool, error)
	IsCommentLiked(ctx context.Context, userID, commentID uint64) (bool, error)
	// LikedCommentIDs 批量查询用户点赞过的评论集合，避免评论列表 N+1
	LikedCommentIDs(ctx context.Context, userID uint64, commentIDs []uint64) (map[uint64]bool, error)
}

type likeRepository struct {
	db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) LikePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	pl := model.PostLike{UserID: userID, PostID: postID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&pl)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *likeRepository) UnlikePost(ctx context.Context, tx *gorm.DB, userID, postID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&model.PostLike{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *likeRepository) IsPostLiked(ctx context.Context, userID, postID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.PostLike{}).
		Where("user_id = ? AND post_id = ?", userID, postID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *likeRepository) LikeComment(ctx context.Context, tx *gorm.DB, userID, commentID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	cl := model.CommentLike{UserID: userID, CommentID: commentID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&cl)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *likeRepository) UnlikeComment(ctx context.Context, tx *gorm.DB, userID, commentID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).
		Where("user_id = ? AND comment_id = ?", userID, commentID).
		Delete(&model.CommentLike{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *likeRepository) IsCommentLiked(ctx context.Context, userID, commentID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.CommentLike{}).
		Where("user_id = ? AND comment_id = ?", userID, commentID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *likeRepository) LikedCommentIDs(ctx context.Context, userID uint64, commentIDs []uint64) (map[uint64]bool, error) {
	out := make(map[uint64]bool, len(commentIDs))
	if len(commentIDs) == 0 {
		return out, nil
	}
	var ids []uint64
	if err := r.db.WithContext(ctx).Model(&model.CommentLike{}).
		Where("user_id = ? AND comment_id IN ?", userID, commentIDs).
		Pluck("comment_id", &ids).Error; err != nil {
		return nil, err
	}
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}
