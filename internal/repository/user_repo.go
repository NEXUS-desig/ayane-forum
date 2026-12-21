package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"forum/internal/model"
)

// UserRepository 用户数据访问接口
type UserRepository interface {
	Create(ctx context.Context, tx *gorm.DB, user *model.User) error
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	GetByIDs(ctx context.Context, ids []uint64) (map[uint64]*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateProfile(ctx context.Context, id uint64, nickname, avatarColor, signature string) error
	UpdateAvatar(ctx context.Context, id uint64, avatar string) error
	UpdatePassword(ctx context.Context, id uint64, passwordHash string) error
	UpdateRole(ctx context.Context, id uint64, role int8) error
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error
	// AddExp 原子增加经验并返回增加后的经验值（事务内调用，行锁保证并发安全）
	AddExp(ctx context.Context, tx *gorm.DB, id uint64, delta int) (int, error)
	// UpdateLevel 更新用户等级
	UpdateLevel(ctx context.Context, tx *gorm.DB, id uint64, level int) error

	// 历史头像
	CreateAvatar(ctx context.Context, userID uint64, avatar string) error
	ListAvatars(ctx context.Context, userID uint64, limit int) ([]*model.UserAvatar, error)
	GetAvatar(ctx context.Context, id uint64) (*model.UserAvatar, error)
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, tx *gorm.DB, user *model.User) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetByIDs 批量查询用户，返回 map[id]*User
func (r *userRepository) GetByIDs(ctx context.Context, ids []uint64) (map[uint64]*model.User, error) {
	m := make(map[uint64]*model.User, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var list []*model.User
	if err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	for _, u := range list {
		m[u.ID] = u
	}
	return m, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, id uint64, nickname, avatarColor, signature string) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"nickname":     nickname,
			"avatar_color": avatarColor,
			"signature":    signature,
		}).Error
}

func (r *userRepository) UpdateAvatar(ctx context.Context, id uint64, avatar string) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("avatar", avatar).Error
}

func (r *userRepository) UpdatePassword(ctx context.Context, id uint64, passwordHash string) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("password_hash", passwordHash).Error
}

func (r *userRepository) UpdateRole(ctx context.Context, id uint64, role int8) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("role", role).Error
}

func (r *userRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr("CASE WHEN "+field+" + ? < 0 THEN 0 ELSE "+field+" + ? END", delta, delta)).Error
}

// AddExp 原子增加经验，返回更新后的经验值。UPDATE 会持有行锁，
// 随后的 SELECT 在事务内读到的是包含本次增加后的最新值。
func (r *userRepository) AddExp(ctx context.Context, tx *gorm.DB, id uint64, delta int) (int, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		UpdateColumn("exp", gorm.Expr("CASE WHEN exp + ? < 0 THEN 0 ELSE exp + ? END", delta, delta))
	if res.Error != nil {
		return 0, res.Error
	}
	var exp int
	if err := db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Pluck("exp", &exp).Error; err != nil {
		return 0, err
	}
	return exp, nil
}

// UpdateLevel 更新用户等级（值未变化时也会执行，无副作用）。
func (r *userRepository) UpdateLevel(ctx context.Context, tx *gorm.DB, id uint64, level int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		UpdateColumn("level", level).Error
}

// CreateAvatar 写入一条历史头像记录（如果该 URL 已存在则跳过）
func (r *userRepository) CreateAvatar(ctx context.Context, userID uint64, avatar string) error {
	// 同一用户相同 URL 不重复记录
	var existing model.UserAvatar
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND avatar = ?", userID, avatar).
		First(&existing).Error
	if err == nil {
		return nil // 已存在，跳过
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.WithContext(ctx).Create(&model.UserAvatar{
		UserID: userID,
		Avatar: avatar,
	}).Error
}

// ListAvatars 按时间倒序返回历史头像
func (r *userRepository) ListAvatars(ctx context.Context, userID uint64, limit int) ([]*model.UserAvatar, error) {
	var list []*model.UserAvatar
	if limit <= 0 {
		limit = 20
	}
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// GetAvatar 按 ID 查询单条历史头像
func (r *userRepository) GetAvatar(ctx context.Context, id uint64) (*model.UserAvatar, error) {
	var a model.UserAvatar
	if err := r.db.WithContext(ctx).First(&a, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}
