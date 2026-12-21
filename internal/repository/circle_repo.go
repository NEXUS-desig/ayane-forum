package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// CircleRepository 圈子成员数据访问层。写入方法幂等，返回 affected 表示本次是否实际变更。
type CircleRepository interface {
	// Join 加入圈子，幂等。返回 inserted=true 表示本次新加入。
	Join(ctx context.Context, tx *gorm.DB, categoryID, userID uint64) (bool, error)
	// Leave 退出圈子，幂等。返回 deleted=true 表示本次实际退出。
	Leave(ctx context.Context, tx *gorm.DB, categoryID, userID uint64) (bool, error)
	IsMember(ctx context.Context, categoryID, userID uint64) (bool, error)
	// JoinedSet 返回用户已加入给定圈子集合中的子集
	JoinedSet(ctx context.Context, userID uint64, categoryIDs []uint64) (map[uint64]bool, error)
	// CategoryIDsByUser 用户加入的全部圈子 ID（动态流 following 使用）
	CategoryIDsByUser(ctx context.Context, userID uint64) ([]uint64, error)
}

type circleRepository struct {
	db *gorm.DB
}

// NewCircleRepository 创建圈子成员仓库
func NewCircleRepository(db *gorm.DB) CircleRepository {
	return &circleRepository{db: db}
}

func (r *circleRepository) Join(ctx context.Context, tx *gorm.DB, categoryID, userID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	m := &model.CircleMember{CategoryID: categoryID, UserID: userID}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(m)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *circleRepository) Leave(ctx context.Context, tx *gorm.DB, categoryID, userID uint64) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).Where("category_id = ? AND user_id = ?", categoryID, userID).
		Delete(&model.CircleMember{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *circleRepository) IsMember(ctx context.Context, categoryID, userID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.CircleMember{}).
		Where("category_id = ? AND user_id = ?", categoryID, userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *circleRepository) JoinedSet(ctx context.Context, userID uint64, categoryIDs []uint64) (map[uint64]bool, error) {
	out := make(map[uint64]bool)
	if userID == 0 || len(categoryIDs) == 0 {
		return out, nil
	}
	var ids []uint64
	if err := r.db.WithContext(ctx).Model(&model.CircleMember{}).
		Where("user_id = ? AND category_id IN ?", userID, categoryIDs).
		Pluck("category_id", &ids).Error; err != nil {
		return nil, err
	}
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (r *circleRepository) CategoryIDsByUser(ctx context.Context, userID uint64) ([]uint64, error) {
	var ids []uint64
	if err := r.db.WithContext(ctx).Model(&model.CircleMember{}).
		Where("user_id = ?", userID).Pluck("category_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}
