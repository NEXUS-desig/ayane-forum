package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// CommentRepository 评论数据访问接口
type CommentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, c *model.Comment) error
	GetByID(ctx context.Context, id uint64) (*model.Comment, error)
	Delete(ctx context.Context, id uint64) error
	ListByPost(ctx context.Context, postID uint64, page, size int) ([]*model.Comment, int64, error)
	ListReplies(ctx context.Context, parentID uint64, page, size int) ([]*model.Comment, int64, error)
	// CountRepliesByParents 批量统计主楼层评论下的子回复数
	CountRepliesByParents(ctx context.Context, parentIDs []uint64) (map[uint64]int, error)
	// NextFloor 在事务内对帖子行加 FOR UPDATE 锁，基于 reply_count 返回下一楼层
	NextFloor(ctx context.Context, tx *gorm.DB, postID uint64) (int, error)
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error
}

type commentRepository struct {
	db *gorm.DB
}

// NewCommentRepository 创建评论仓库
func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, tx *gorm.DB, c *model.Comment) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(c).Error
}

func (r *commentRepository) GetByID(ctx context.Context, id uint64) (*model.Comment, error) {
	var c model.Comment
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *commentRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.Comment{}, id).Error
}

func (r *commentRepository) ListByPost(ctx context.Context, postID uint64, page, size int) ([]*model.Comment, int64, error) {
	var list []*model.Comment
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Comment{}).Where("post_id = ? AND parent_id IS NULL", postID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("floor ASC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *commentRepository) ListReplies(ctx context.Context, parentID uint64, page, size int) ([]*model.Comment, int64, error) {
	var list []*model.Comment
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Comment{}).Where("parent_id = ?", parentID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at ASC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *commentRepository) CountRepliesByParents(ctx context.Context, parentIDs []uint64) (map[uint64]int, error) {
	out := make(map[uint64]int, len(parentIDs))
	if len(parentIDs) == 0 {
		return out, nil
	}
	type row struct {
		ParentID uint64
		Cnt      int
	}
	var rows []row
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).
		Select("parent_id, COUNT(*) AS cnt").
		Where("parent_id IN ?", parentIDs).
		Group("parent_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		out[rw.ParentID] = rw.Cnt
	}
	return out, nil
}

// NextFloor 在事务内对帖子行加 FOR UPDATE 锁，基于 reply_count 返回下一楼层
func (r *commentRepository) NextFloor(ctx context.Context, tx *gorm.DB, postID uint64) (int, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	var post model.Post
	if err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&post, postID).Error; err != nil {
		return 0, err
	}
	return post.ReplyCount + 1, nil
}

func (r *commentRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Comment{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr(field+" + ?", delta)).Error
}
