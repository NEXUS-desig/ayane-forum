package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
)

// PostRepository 帖子数据访问接口
type PostRepository interface {
	Create(ctx context.Context, tx *gorm.DB, post *model.Post) error
	GetByID(ctx context.Context, id uint64) (*model.Post, error)
	Update(ctx context.Context, id uint64, title, content string) error
	Delete(ctx context.Context, tx *gorm.DB, id uint64) error
	ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error)
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
	// ListLatest 全站最新帖子（按最后回复时间倒序）
	ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error)
	// ListFeedLatest 动态流：全站最新帖子（按发布时间倒序）
	ListFeedLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error)
	// ListFeedHot 动态流：近段时间热门帖子（点赞*3 + 评论*2 + 浏览/10 倒序）
	ListFeedHot(ctx context.Context, since time.Time, page, size int) ([]*model.Post, int64, error)
	// ListFeedFollowing 动态流：我关注的用户 ∪ 我加入的圈子的帖子（去重，按发布时间倒序）
	ListFeedFollowing(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
	// ListRecentByUser 用户最近发布的帖子（公开主页 recent_posts）
	ListRecentByUser(ctx context.Context, userID uint64, limit int) ([]*model.Post, error)
	CountByUser(ctx context.Context, userID uint64) (int64, error)
	// SumLikesByUser 用户帖子累计获得的点赞数
	SumLikesByUser(ctx context.Context, userID uint64) (int64, error)
	// CountByUsersSince 批量统计用户自 since（含）以来发帖数；since 为零值时不限时间
	CountByUsersSince(ctx context.Context, userIDs []uint64, since time.Time) (map[uint64]int, error)
	UpdateReplyMeta(ctx context.Context, tx *gorm.DB, postID, userID uint64, t time.Time) error
	// DecrementReplyCount 减少回复数（不低于 0），删除评论时调用
	DecrementReplyCount(ctx context.Context, tx *gorm.DB, postID uint64, delta int) error
	IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error
	UpdateStatus(ctx context.Context, id uint64, status int8) error
}

type postRepository struct {
	db *gorm.DB
}

// NewPostRepository 创建帖子仓库
func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, tx *gorm.DB, post *model.Post) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(post).Error
}

func (r *postRepository) GetByID(ctx context.Context, id uint64) (*model.Post, error) {
	var p model.Post
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) Update(ctx context.Context, id uint64, title, content string) error {
	return r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		Updates(map[string]interface{}{"title": title, "content": content}).Error
}

func (r *postRepository) Delete(ctx context.Context, tx *gorm.DB, id uint64) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Delete(&model.Post{}, id).Error
}

func (r *postRepository) ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{}).Where("category_id = ?", catID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("last_reply_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("last_reply_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListFeedLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("created_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListFeedHot(ctx context.Context, since time.Time, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Post{}).Where("created_at >= ?", since)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("(like_count * 3 + reply_count * 2 + view_count / 10) DESC, created_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListFeedFollowing(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	var list []*model.Post
	var total int64
	followees := r.db.Model(&model.Follow{}).Select("followee_id").Where("follower_id = ?", userID)
	circles := r.db.Model(&model.CircleMember{}).Select("category_id").Where("user_id = ?", userID)
	q := r.db.WithContext(ctx).Model(&model.Post{}).
		Where("user_id IN (?) OR category_id IN (?)", followees, circles)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*model.Post{}, 0, nil
	}
	if err := q.Order("created_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postRepository) ListRecentByUser(ctx context.Context, userID uint64, limit int) ([]*model.Post, error) {
	var list []*model.Post
	if err := r.db.WithContext(ctx).Model(&model.Post{}).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").Limit(limit).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *postRepository) CountByUser(ctx context.Context, userID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Post{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *postRepository) SumLikesByUser(ctx context.Context, userID uint64) (int64, error) {
	var sum int64
	err := r.db.WithContext(ctx).Model(&model.Post{}).
		Select("COALESCE(SUM(like_count), 0)").
		Where("user_id = ?", userID).Scan(&sum).Error
	return sum, err
}

func (r *postRepository) CountByUsersSince(ctx context.Context, userIDs []uint64, since time.Time) (map[uint64]int, error) {
	out := make(map[uint64]int)
	if len(userIDs) == 0 {
		return out, nil
	}
	type row struct {
		UserID uint64
		Cnt    int
	}
	var rows []row
	q := r.db.WithContext(ctx).Model(&model.Post{}).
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

func (r *postRepository) UpdateReplyMeta(ctx context.Context, tx *gorm.DB, postID, userID uint64, t time.Time) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).
		Updates(map[string]interface{}{
			"reply_count":        gorm.Expr("reply_count + ?", 1),
			"last_reply_at":      t,
			"last_reply_user_id": userID,
		}).Error
}

func (r *postRepository) DecrementReplyCount(ctx context.Context, tx *gorm.DB, postID uint64, delta int) error {
	if delta <= 0 {
		return nil
	}
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", postID).
		UpdateColumn("reply_count", gorm.Expr("CASE WHEN reply_count - ? < 0 THEN 0 ELSE reply_count - ? END", delta, delta)).Error
}

func (r *postRepository) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		UpdateColumn(field, gorm.Expr("CASE WHEN "+field+" + ? < 0 THEN 0 ELSE "+field+" + ? END", delta, delta)).Error
}

func (r *postRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	// 不依据 RowsAffected 判断存在性：MySQL 在“值未变化”时 affected rows 也为 0
	return r.db.WithContext(ctx).Model(&model.Post{}).Where("id = ?", id).
		Update("status", status).Error
}
