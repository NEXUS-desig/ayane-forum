package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// FollowRepository 关注关系数据访问层。写入幂等。
type FollowRepository interface {
	Follow(ctx context.Context, followerID, followeeID uint64) (bool, error)
	Unfollow(ctx context.Context, followerID, followeeID uint64) (bool, error)
	IsFollowing(ctx context.Context, followerID, followeeID uint64) (bool, error)
	CountFollowers(ctx context.Context, userID uint64) (int64, error)
	CountFollowing(ctx context.Context, userID uint64) (int64, error)
	// Followers 粉丝列表（关注该用户的人），按关注时间倒序
	Followers(ctx context.Context, userID uint64, page, size int) ([]uint64, int64, error)
	// Following 该用户关注的人，按关注时间倒序
	Following(ctx context.Context, userID uint64, page, size int) ([]uint64, int64, error)
	// FolloweeIDs 用户关注的全部用户 ID（动态流 following 使用）
	FolloweeIDs(ctx context.Context, userID uint64) ([]uint64, error)
}

type followRepository struct {
	db *gorm.DB
}

// NewFollowRepository 创建关注关系仓库
func NewFollowRepository(db *gorm.DB) FollowRepository {
	return &followRepository{db: db}
}

func (r *followRepository) Follow(ctx context.Context, followerID, followeeID uint64) (bool, error) {
	f := &model.Follow{FollowerID: followerID, FolloweeID: followeeID}
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(f)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *followRepository) Unfollow(ctx context.Context, followerID, followeeID uint64) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).
		Delete(&model.Follow{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *followRepository) IsFollowing(ctx context.Context, followerID, followeeID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Follow{}).
		Where("follower_id = ? AND followee_id = ?", followerID, followeeID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *followRepository) CountFollowers(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Follow{}).Where("followee_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *followRepository) CountFollowing(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Follow{}).Where("follower_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *followRepository) Followers(ctx context.Context, userID uint64, page, size int) ([]uint64, int64, error) {
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Follow{}).Where("followee_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ids []uint64
	if err := q.Order("created_at DESC, id DESC").
		Offset((page-1)*size).Limit(size).
		Pluck("follower_id", &ids).Error; err != nil {
		return nil, 0, err
	}
	return ids, total, nil
}

func (r *followRepository) Following(ctx context.Context, userID uint64, page, size int) ([]uint64, int64, error) {
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Follow{}).Where("follower_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ids []uint64
	if err := q.Order("created_at DESC, id DESC").
		Offset((page-1)*size).Limit(size).
		Pluck("followee_id", &ids).Error; err != nil {
		return nil, 0, err
	}
	return ids, total, nil
}

func (r *followRepository) FolloweeIDs(ctx context.Context, userID uint64) ([]uint64, error) {
	var ids []uint64
	if err := r.db.WithContext(ctx).Model(&model.Follow{}).
		Where("follower_id = ?", userID).Pluck("followee_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}
