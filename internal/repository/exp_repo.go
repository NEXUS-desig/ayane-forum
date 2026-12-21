package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// ExpRepository 经验流水数据访问层。
type ExpRepository interface {
	// Create 写入经验流水，幂等（唯一键冲突时忽略）。返回 inserted=true 表示本次实际入账。
	Create(ctx context.Context, tx *gorm.DB, log *model.ExpLog) (bool, error)
	// SumByUser 用户全部有效（amount>0）经验总和
	SumByUser(ctx context.Context, userID uint64) (int, error)
	// SumSince 按用户汇总 since（含）之后的有效经验，用于排行榜；since 为 nil 表示全部
	SumSince(ctx context.Context, since *time.Time) (map[uint64]int, error)
	// AmountByRef 查询某条经验流水的金额（用于签到今日经验展示）
	AmountByRef(ctx context.Context, userID uint64, reason, refID string) (int, error)
}

type expRepository struct {
	db *gorm.DB
}

// NewExpRepository 创建经验流水仓库
func NewExpRepository(db *gorm.DB) ExpRepository {
	return &expRepository{db: db}
}

func (r *expRepository) Create(ctx context.Context, tx *gorm.DB, log *model.ExpLog) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(log)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *expRepository) SumByUser(ctx context.Context, userID uint64) (int, error) {
	var sum int
	err := r.db.WithContext(ctx).Model(&model.ExpLog{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("user_id = ? AND amount > 0", userID).Scan(&sum).Error
	return sum, err
}

func (r *expRepository) SumSince(ctx context.Context, since *time.Time) (map[uint64]int, error) {
	type row struct {
		UserID uint64
		Total  int
	}
	var rows []row
	q := r.db.WithContext(ctx).Model(&model.ExpLog{}).
		Select("user_id, SUM(amount) AS total").
		Where("amount > 0")
	if since != nil {
		q = q.Where("created_at >= ?", *since)
	}
	if err := q.Group("user_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint64]int, len(rows))
	for _, rw := range rows {
		out[rw.UserID] = rw.Total
	}
	return out, nil
}

func (r *expRepository) AmountByRef(ctx context.Context, userID uint64, reason, refID string) (int, error) {
	var amount int
	err := r.db.WithContext(ctx).Model(&model.ExpLog{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("user_id = ? AND reason = ? AND ref_id = ?", userID, reason, refID).
		Scan(&amount).Error
	return amount, err
}
