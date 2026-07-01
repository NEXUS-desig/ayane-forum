package service

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// CategoryService 版块管理服务接口
type CategoryService interface {
	Create(ctx context.Context, name, description string, sortOrder int) (*model.Category, error)
	Update(ctx context.Context, id uint64, name, description string, sortOrder int) error
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context) ([]*model.Category, error)
	Get(ctx context.Context, id uint64) (*model.Category, error)
}

type categoryService struct {
	db     *gorm.DB
	repo   repository.CategoryRepository
	logger *slog.Logger
}

// NewCategoryService 创建版块服务
func NewCategoryService(db *gorm.DB, repo repository.CategoryRepository) CategoryService {
	return &categoryService{db: db, repo: repo, logger: slog.Default()}
}

func (s *categoryService) Create(ctx context.Context, name, description string, sortOrder int) (*model.Category, error) {
	if name == "" {
		return nil, apperr.ErrBadRequest
	}
	c := &model.Category{
		Name:        name,
		Description: description,
		SortOrder:   sortOrder,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, apperr.ErrInternal
	}
	return c, nil
}

func (s *categoryService) Update(ctx context.Context, id uint64, name, description string, sortOrder int) error {
	if name == "" {
		return apperr.ErrBadRequest
	}
	if exists, err := s.checkExists(ctx, id); err != nil {
		return apperr.ErrInternal
	} else if !exists {
		return apperr.ErrNotFound
	}
	return s.repo.Update(ctx, id, name, description, sortOrder)
}

func (s *categoryService) Delete(ctx context.Context, id uint64) error {
	if exists, err := s.checkExists(ctx, id); err != nil {
		return apperr.ErrInternal
	} else if !exists {
		return apperr.ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *categoryService) List(ctx context.Context) ([]*model.Category, error) {
	return s.repo.List(ctx)
}

func (s *categoryService) Get(ctx context.Context, id uint64) (*model.Category, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if c == nil {
		return nil, apperr.ErrNotFound
	}
	return c, nil
}

func (s *categoryService) checkExists(ctx context.Context, id uint64) (bool, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	return c != nil, nil
}
