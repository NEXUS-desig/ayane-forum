package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// CheckinRepository 签到记录数据访问层。
type CheckinRepository interface {
	// Create 写入当日签到，幂等。返回 inserted=true 表示本次实际签到成功。
	Create(ctx context.Context, tx *gorm.DB, userID uint64, date string) (bool, error)
	Exists(ctx context.Context, userID uint64, date string) (bool, error)
	CountByUser(ctx context.Context, userID uint64) (int64, error)
	// CountByUsersSince 批量统计用户在 sinceDate（含）之后的签到天数
	CountByUsersSince(ctx context.Context, userIDs []uint64, sinceDate string) (map[uint64]int, error)
}

type checkinRepository struct {
	db *gorm.DB
}

// NewCheckinRepository 创建签到仓库
func NewCheckinRepository(db *gorm.DB) CheckinRepository {
	return &checkinRepository{db: db}
}

func (r *checkinRepository) Create(ctx context.Context, tx *gorm.DB, userID uint64, date string) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	c := &model.Checkin{UserID: userID, CheckinDate: date}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(c)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *checkinRepository) Exists(ctx context.Context, userID uint64, date string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Checkin{}).
		Where("user_id = ? AND checkin_date = ?", userID, date).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *checkinRepository) CountByUser(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Checkin{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *checkinRepository) CountByUsersSince(ctx context.Context, userIDs []uint64, sinceDate string) (map[uint64]int, error) {
	out := make(map[uint64]int)
	if len(userIDs) == 0 {
		return out, nil
	}
	type row struct {
		UserID uint64
		Cnt    int
	}
	var rows []row
	q := r.db.WithContext(ctx).Model(&model.Checkin{}).
		Select("user_id, COUNT(*) AS cnt").
		Where("user_id IN ?", userIDs)
	if sinceDate != "" {
		q = q.Where("checkin_date >= ?", sinceDate)
	}
	if err := q.Group("user_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		out[rw.UserID] = rw.Cnt
	}
	return out, nil
}
