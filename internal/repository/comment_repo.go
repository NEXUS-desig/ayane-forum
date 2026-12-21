package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

// CommentRepository 评论数据访问接口
type CommentRepository interface {
	Create(ctx context.Context, tx *gorm.DB, c *model.Comment) error
	GetByID(ctx context.Context, id uint64) (*model.Comment, error)
	Delete(ctx context.Context, id uint64) error
	// DeleteWithReplies 软删除评论及其所有子回复，返回实际删除的评论数（含子回复）
	DeleteWithReplies(ctx context.Context, tx *gorm.DB, id uint64) (int64, error)
	ListByPost(ctx context.Context, postID uint64, page, size int) ([]*model.Comment, int64, error)
	ListReplies(ctx context.Context, parentID uint64, page, size int) ([]*model.Comment, int64, error)
	// CountRepliesByParents 批量统计主楼层评论下的子回复数
	CountRepliesByParents(ctx context.Context, parentIDs []uint64) (map[uint64]int, error)
	// NextFloor 在事务内对帖子行加 FOR UPDATE 锁，基于历史最大楼层返回下一楼层（避免删除后楼层号复用）
	NextFloor(ctx context.Context, tx *gorm.DB, postID uint64) (int, error)
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error
	CountByUser(ctx context.Context, userID uint64) (int64, error)
	// SumLikesByUser 用户评论累计获得的点赞数
	SumLikesByUser(ctx context.Context, userID uint64) (int64, error)
	// CountByUsersSince 批量统计用户自 since（含）以来评论数；since 为零值时不限时间
	CountByUsersSince(ctx context.Context, userIDs []uint64, since time.Time) (map[uint64]int, error)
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

// DeleteWithReplies 在同一事务内软删除子回复与评论本身，避免遗留孤立回复
func (r *commentRepository) DeleteWithReplies(ctx context.Context, tx *gorm.DB, id uint64) (int64, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	var total int64
	childRes := db.WithContext(ctx).Where("parent_id = ?", id).Delete(&model.Comment{})
	if childRes.Error != nil {
		return 0, childRes.Error
	}
	total += childRes.RowsAffected
	res := db.WithContext(ctx).Delete(&model.Comment{}, id)
	if res.Error != nil {
		return 0, res.Error
	}
	total += res.RowsAffected
	return total, nil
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

// NextFloor 在事务内对帖子行加 FOR UPDATE 锁（串行化同帖评论），
// 再取历史最大楼层 + 1。使用 MAX(floor) 而非 reply_count，删除评论后楼层号不会复用。
func (r *commentRepository) NextFloor(ctx context.Context, tx *gorm.DB, postID uint64) (int, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	var post model.Post
	if err := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").
		First(&post, postID).Error; err != nil {
		return 0, err
	}
	var maxFloor int
	if err := db.WithContext(ctx).Unscoped().Model(&model.Comment{}).
		Where("post_id = ?", postID).
		Select("COALESCE(MAX(floor), 0)").
		Scan(&maxFloor).Error; err != nil {
		return 0, err
	}
	return maxFloor + 1, nil
}

func (r *commentRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Comment{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr("CASE WHEN "+field+" + ? < 0 THEN 0 ELSE "+field+" + ? END", delta, delta)).Error
}

func (r *commentRepository) CountByUser(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *commentRepository) SumLikesByUser(ctx context.Context, userID uint64) (int64, error) {
	var sum int64
	err := r.db.WithContext(ctx).Model(&model.Comment{}).
		Select("COALESCE(SUM(like_count), 0)").
		Where("user_id = ?", userID).Scan(&sum).Error
	return sum, err
}

func (r *commentRepository) CountByUsersSince(ctx context.Context, userIDs []uint64, since time.Time) (map[uint64]int, error) {
	out := make(map[uint64]int)
	if len(userIDs) == 0 {
		return out, nil
	}
	type row struct {
		UserID uint64
		Cnt    int
	}
	var rows []row
	q := r.db.WithContext(ctx).Model(&model.Comment{}).
		Select("user_id, COUNT(*) AS cnt").
		Where("user_id IN ?", userIDs)
	if !since.IsZero() {
		q = q.Where("created_at >= ?", since)
	}
	if err := q.Group("user_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		out[rw.UserID] = rw.Cnt
	}
	return out, nil
}
