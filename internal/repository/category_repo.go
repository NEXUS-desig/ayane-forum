package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"forum/internal/model"
)

// CategoryRepository 版块数据访问接口
type CategoryRepository interface {
	Create(ctx context.Context, c *model.Category) error
	Update(ctx context.Context, id uint64, name, description string, sortOrder int) error
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*model.Category, error)
	List(ctx context.Context) ([]*model.Category, error)
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error
	// IncrementMemberCount 调整圈子成员数（不低于 0）
	IncrementMemberCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error
}

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 创建版块仓库
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, c *model.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *categoryRepository) Update(ctx context.Context, id uint64, name, description string, sortOrder int) error {
	return r.db.WithContext(ctx).Model(&model.Category{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":        name,
			"description": description,
			"sort_order":  sortOrder,
		}).Error
}

func (r *categoryRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.Category{}, id).Error
}

func (r *categoryRepository) GetByID(ctx context.Context, id uint64) (*model.Category, error) {
	var c model.Category
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepository) List(ctx context.Context) ([]*model.Category, error) {
	var list []*model.Category
	if err := r.db.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *categoryRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Category{}).Where("id = ?", id).
		UpdateColumn("post_count", gorm.Expr("CASE WHEN post_count + ? < 0 THEN 0 ELSE post_count + ? END", delta, delta)).Error
}

func (r *categoryRepository) IncrementMemberCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Category{}).Where("id = ?", id).
		UpdateColumn("member_count", gorm.Expr("CASE WHEN member_count + ? < 0 THEN 0 ELSE member_count + ? END", delta, delta)).Error
}
