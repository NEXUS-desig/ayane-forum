package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// beijingZone 业务日期统一按北京时间（UTC+8）自然日计算。
var beijingZone = time.FixedZone("CST", 8*3600)

func beijingDate(t time.Time) string {
	return t.In(beijingZone).Format("2006-01-02")
}

// CheckinStatus 签到状态
type CheckinStatus struct {
	CheckedInToday bool    `json:"checked_in_today"`
	Streak         int     `json:"streak"`
	TotalDays      int     `json:"total_days"`
	TodayExp       int     `json:"today_exp"`
	Level          int     `json:"level"`
	Exp            int     `json:"exp"`
	NextLevelExp   int     `json:"next_level_exp"`
	Progress       float64 `json:"progress"`
}

// CheckinResult 签到结果
type CheckinResult struct {
	CheckedInToday bool    `json:"checked_in_today"`
	Already        bool    `json:"already"`
	Streak         int     `json:"streak"`
	GainedExp      int     `json:"gained_exp"`
	Level          int     `json:"level"`
	Exp            int     `json:"exp"`
	NextLevelExp   int     `json:"next_level_exp"`
	Progress       float64 `json:"progress"`
}

// CheckinService 每日签到服务
type CheckinService interface {
	Status(ctx context.Context, userID uint64) (*CheckinStatus, error)
	Checkin(ctx context.Context, userID uint64) (*CheckinResult, error)
}

type checkinService struct {
	db          *gorm.DB
	userRepo    repository.UserRepository
	checkinRepo repository.CheckinRepository
	expRepo     repository.ExpRepository
	expSvc      ExpService
	now         func() time.Time
}

// NewCheckinService 创建签到服务
func NewCheckinService(db *gorm.DB, userRepo repository.UserRepository, checkinRepo repository.CheckinRepository, expRepo repository.ExpRepository, expSvc ExpService) CheckinService {
	return &checkinService{
		db:          db,
		userRepo:    userRepo,
		checkinRepo: checkinRepo,
		expRepo:     expRepo,
		expSvc:      expSvc,
		now:         time.Now,
	}
}

// Status 查询签到状态。
func (s *checkinService) Status(ctx context.Context, userID uint64) (*CheckinStatus, error) {
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if u == nil {
		return nil, apperr.ErrNotFound
	}
	now := s.now()
	today := beijingDate(now)
	yesterday := beijingDate(now.AddDate(0, 0, -1))
	checked := u.LastCheckinDate == today
	streak := 0
	// 今天已签或昨天签过，连续天数仍然有效；更早则已断签。
	if checked || u.LastCheckinDate == yesterday {
		streak = u.CheckinStreak
	}
	total, err := s.checkinRepo.CountByUser(ctx, userID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	todayExp := 0
	if checked && s.expRepo != nil {
		todayExp, err = s.expRepo.AmountByRef(ctx, userID, model.ExpReasonCheckin, today)
		if err != nil {
			return nil, apperr.ErrInternal
		}
	}
	level := u.Level
	if level <= 0 {
		level = LevelForExp(u.Exp)
	}
	return &CheckinStatus{
		CheckedInToday: checked,
		Streak:         streak,
		TotalDays:      int(total),
		TodayExp:       todayExp,
		Level:          level,
		Exp:            u.Exp,
		NextLevelExp:   NextLevelExp(u.Exp),
		Progress:       LevelProgress(u.Exp),
	}, nil
}

// Checkin 当日签到（北京时间自然日）。
// 先以 (user_id, checkin_date) 唯一索引插入，插入成功的一方负责加经验，并发下只会成功一次。
func (s *checkinService) Checkin(ctx context.Context, userID uint64) (*CheckinResult, error) {
	now := s.now()
	today := beijingDate(now)
	yesterday := beijingDate(now.AddDate(0, 0, -1))

	var (
		already bool
		streak  int
		gained  int
		exp     int
		level   int
	)
	err := s.db.Transaction(func(tx *gorm.DB) error {
		inserted, err := s.checkinRepo.Create(ctx, tx, userID, today)
		if err != nil {
			return err
		}
		if !inserted {
			already = true
			return nil
		}
		var u model.User
		if err := tx.WithContext(ctx).First(&u, userID).Error; err != nil {
			return err
		}
		streak = 1
		if u.LastCheckinDate == yesterday {
			streak = u.CheckinStreak + 1
		}
		if err := tx.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).
			Updates(map[string]interface{}{
				"checkin_streak":    streak,
				"last_checkin_date": today,
			}).Error; err != nil {
			return err
		}
		// 基础 +5，连续第 n 天额外 min(n-1, 6)
		gained = 5
		if streak > 1 {
			extra := streak - 1
			if extra > 6 {
				extra = 6
			}
			gained += extra
		}
		if s.expSvc != nil {
			if _, err := s.expSvc.AwardTx(ctx, tx, userID, gained, model.ExpReasonCheckin, today); err != nil {
				return err
			}
		}
		var updated model.User
		if err := tx.WithContext(ctx).Select("id", "exp", "level").First(&updated, userID).Error; err != nil {
			return err
		}
		exp, level = updated.Exp, updated.Level
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.ErrNotFound
		}
		var appErr *apperr.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperr.ErrInternal
	}
	if already {
		st, err := s.Status(ctx, userID)
		if err != nil {
			return nil, err
		}
		return &CheckinResult{
			CheckedInToday: true,
			Already:        true,
			Streak:         st.Streak,
			GainedExp:      0,
			Level:          st.Level,
			Exp:            st.Exp,
			NextLevelExp:   st.NextLevelExp,
			Progress:       st.Progress,
		}, nil
	}
	return &CheckinResult{
		CheckedInToday: true,
		Already:        false,
		Streak:         streak,
		GainedExp:      gained,
		Level:          level,
		Exp:            exp,
		NextLevelExp:   NextLevelExp(exp),
		Progress:       LevelProgress(exp),
	}, nil
}
