package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
)

// expLevelThresholds 等级阈值：exp 达到该值即对应等级（下标 0 为 Lv1，Lv15 封顶）。
var expLevelThresholds = []int{
	0, 100, 250, 450, 700, 1000, 1400, 1900, 2500, 3200, 4000, 5000, 6200, 7600, 9200,
}

// MaxLevel 最高等级
const MaxLevel = 15

// LevelForExp 根据经验计算等级（Lv1..Lv15）。
func LevelForExp(exp int) int {
	if exp < 0 {
		exp = 0
	}
	level := 1
	for i, threshold := range expLevelThresholds {
		if exp >= threshold {
			level = i + 1
		} else {
			break
		}
	}
	return level
}

// NextLevelExp 升到下一级所需的绝对经验值；满级时返回当前经验值。
func NextLevelExp(exp int) int {
	if exp < 0 {
		exp = 0
	}
	if exp >= expLevelThresholds[len(expLevelThresholds)-1] {
		return exp
	}
	return expLevelThresholds[LevelForExp(exp)]
}

// LevelProgress 当前等级到下一级的进度（0..1）；满级返回 1。
func LevelProgress(exp int) float64 {
	if exp < 0 {
		exp = 0
	}
	level := LevelForExp(exp)
	if level >= MaxLevel {
		return 1
	}
	cur := expLevelThresholds[level-1]
	next := expLevelThresholds[level]
	if next <= cur {
		return 1
	}
	p := float64(exp-cur) / float64(next-cur)
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

// ExpService 经验/等级服务。
// AwardTx 在调用方事务内写流水 + 更新经验/等级，(user_id, reason, ref_id) 唯一保证幂等。
type ExpService interface {
	Award(ctx context.Context, userID uint64, amount int, reason, refID string) error
	// AwardTx 在事务内发放经验，返回 inserted=false 表示因幂等键冲突未重复发放。
	AwardTx(ctx context.Context, tx *gorm.DB, userID uint64, amount int, reason, refID string) (bool, error)
}

type expService struct {
	db       *gorm.DB
	userRepo repository.UserRepository
	expRepo  repository.ExpRepository
	logger   *slog.Logger
}

// NewExpService 创建经验服务
func NewExpService(db *gorm.DB, userRepo repository.UserRepository, expRepo repository.ExpRepository) ExpService {
	return &expService{db: db, userRepo: userRepo, expRepo: expRepo, logger: slog.Default()}
}

// Award 在独立事务中发放经验，失败仅记录日志（不影响发帖/评论等主流程）。
func (s *expService) Award(ctx context.Context, userID uint64, amount int, reason, refID string) error {
	if s.db == nil || s.userRepo == nil || s.expRepo == nil {
		return nil
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		_, err := s.AwardTx(ctx, tx, userID, amount, reason, refID)
		return err
	})
	if err != nil {
		s.logger.Error("award exp failed", "error", err, "user_id", userID, "reason", reason, "ref_id", refID)
	}
	return err
}

func (s *expService) AwardTx(ctx context.Context, tx *gorm.DB, userID uint64, amount int, reason, refID string) (bool, error) {
	if amount <= 0 || userID == 0 || s.userRepo == nil || s.expRepo == nil {
		return false, nil
	}
	if refID == "" {
		refID = uniqueExpRefID()
	}
	inserted, err := s.expRepo.Create(ctx, tx, &model.ExpLog{
		UserID: userID,
		Amount: amount,
		Reason: reason,
		RefID:  refID,
	})
	if err != nil {
		return false, err
	}
	if !inserted {
		return false, nil
	}
	newExp, err := s.userRepo.AddExp(ctx, tx, userID, amount)
	if err != nil {
		return false, err
	}
	newLevel := LevelForExp(newExp)
	if err := s.userRepo.UpdateLevel(ctx, tx, userID, newLevel); err != nil {
		return false, err
	}
	return true, nil
}

// uniqueExpRefID 为未提供业务引用的经验事件生成唯一 ref_id。
func uniqueExpRefID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}
