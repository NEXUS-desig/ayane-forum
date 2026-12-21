package service

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/middleware"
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
	// Join 加入圈子（幂等），返回最新成员数
	Join(ctx context.Context, categoryID, userID uint64) (int, error)
	// Leave 退出圈子（幂等），返回最新成员数
	Leave(ctx context.Context, categoryID, userID uint64) (int, error)
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
}

type categoryService struct {
	db         *gorm.DB
	repo       repository.CategoryRepository
	circleRepo repository.CircleRepository
	logger     *slog.Logger
	audit      AuditService
}

// NewCategoryService 创建版块服务。circleRepo 可选，注入后列表/详情会附带 joined 字段。
func NewCategoryService(db *gorm.DB, repo repository.CategoryRepository, circleRepo ...repository.CircleRepository) CategoryService {
	var cr repository.CircleRepository
	if len(circleRepo) > 0 {
		cr = circleRepo[0]
	}
	return &categoryService{db: db, repo: repo, circleRepo: cr, logger: slog.Default()}
}

// SetAudit 注入审计服务
func (s *categoryService) SetAudit(audit AuditService) {
	s.audit = audit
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
	// 落审计：操作者通过 middleware.UserID(ctx) 读取
	if s.audit != nil {
		s.audit.LogAsync(
			middleware.UserID(ctx),
			model.AuditActionCategoryCreate,
			model.AuditTargetCategory,
			c.ID,
			toJSON(c),
			middleware.ClientIP(ctx),
		)
	}
	return c, nil
}

func (s *categoryService) Update(ctx context.Context, id uint64, name, description string, sortOrder int) error {
	if name == "" {
		return apperr.ErrBadRequest
	}
	old, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperr.ErrInternal
	}
	if old == nil {
		return apperr.ErrNotFound
	}
	if err := s.repo.Update(ctx, id, name, description, sortOrder); err != nil {
		return apperr.ErrInternal
	}
	// 落审计：detail 同时记录变更前快照与变更后字段
	if s.audit != nil {
		s.audit.LogAsync(
			middleware.UserID(ctx),
			model.AuditActionCategoryUpdate,
			model.AuditTargetCategory,
			id,
			toJSON(map[string]interface{}{
				"old": old,
				"new": map[string]interface{}{
					"name": name, "description": description, "sort_order": sortOrder,
				},
			}),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

func (s *categoryService) Delete(ctx context.Context, id uint64) error {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperr.ErrInternal
	}
	if c == nil {
		return apperr.ErrNotFound
	}
	// 版块下仍有未删除帖子时拒绝删除，避免帖子变成无归属的孤儿数据
	var postCount int64
	if err := s.db.WithContext(ctx).Model(&model.Post{}).Where("category_id = ?", id).Count(&postCount).Error; err != nil {
		return apperr.ErrInternal
	}
	if postCount > 0 {
		return apperr.New(40901, 409, "版块下仍有帖子，无法删除")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperr.ErrInternal
	}
	// 落审计：detail 记录被删版块快照
	if s.audit != nil {
		s.audit.LogAsync(
			middleware.UserID(ctx),
			model.AuditActionCategoryDelete,
			model.AuditTargetCategory,
			id,
			toJSON(c),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

func (s *categoryService) List(ctx context.Context) ([]*model.Category, error) {
	cats, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	s.fillJoined(ctx, cats)
	return cats, nil
}

func (s *categoryService) Get(ctx context.Context, id uint64) (*model.Category, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if c == nil {
		return nil, apperr.ErrNotFound
	}
	s.fillJoined(ctx, []*model.Category{c})
	return c, nil
}

// fillJoined 按当前登录用户批量填充 joined 字段。
func (s *categoryService) fillJoined(ctx context.Context, cats []*model.Category) {
	if s.circleRepo == nil || len(cats) == 0 {
		return
	}
	uid := middleware.UserID(ctx)
	if uid == 0 {
		return
	}
	ids := make([]uint64, 0, len(cats))
	for _, c := range cats {
		ids = append(ids, c.ID)
	}
	joined, err := s.circleRepo.JoinedSet(ctx, uid, ids)
	if err != nil {
		s.logger.Warn("load circle joined state failed", "error", err)
		return
	}
	for _, c := range cats {
		c.Joined = joined[c.ID]
	}
}

// Join 加入圈子，幂等；唯一索引保证并发下只计一次成员数。
func (s *categoryService) Join(ctx context.Context, categoryID, userID uint64) (int, error) {
	if s.circleRepo == nil {
		return 0, apperr.ErrInternal
	}
	c, err := s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if c == nil {
		return 0, apperr.ErrNotFound
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		inserted, err := s.circleRepo.Join(ctx, tx, categoryID, userID)
		if err != nil {
			return err
		}
		if inserted {
			return s.repo.IncrementMemberCount(ctx, tx, categoryID, 1)
		}
		return nil
	})
	if err != nil {
		s.logger.Error("join circle failed", "error", err, "category_id", categoryID, "user_id", userID)
		return 0, apperr.ErrInternal
	}
	c, err = s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if c == nil {
		return 0, apperr.ErrNotFound
	}
	return c.MemberCount, nil
}

// Leave 退出圈子，幂等。
func (s *categoryService) Leave(ctx context.Context, categoryID, userID uint64) (int, error) {
	if s.circleRepo == nil {
		return 0, apperr.ErrInternal
	}
	c, err := s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if c == nil {
		return 0, apperr.ErrNotFound
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		deleted, err := s.circleRepo.Leave(ctx, tx, categoryID, userID)
		if err != nil {
			return err
		}
		if deleted {
			return s.repo.IncrementMemberCount(ctx, tx, categoryID, -1)
		}
		return nil
	})
	if err != nil {
		s.logger.Error("leave circle failed", "error", err, "category_id", categoryID, "user_id", userID)
		return 0, apperr.ErrInternal
	}
	c, err = s.repo.GetByID(ctx, categoryID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if c == nil {
		return 0, apperr.ErrNotFound
	}
	return c.MemberCount, nil
}

func (s *categoryService) checkExists(ctx context.Context, id uint64) (bool, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	return c != nil, nil
}
