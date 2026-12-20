package service

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// CommentService 评论业务服务接口
type CommentService interface {
	Create(ctx context.Context, postID, userID, parentID uint64, content string) (*model.Comment, error)
	Delete(ctx context.Context, userID, commentID uint64) error
	ListByPost(ctx context.Context, postID, viewerID uint64, page, size int) ([]*model.Comment, int64, error)
	ListReplies(ctx context.Context, parentID, viewerID uint64, page, size int) ([]*model.Comment, int64, error)
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
}

type commentService struct {
	db          *gorm.DB
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
	subRepo     repository.SubscriptionRepository
	likeRepo    repository.LikeRepository
	notifier    Notifier
	logger      *slog.Logger
	audit       AuditService
}

// SetAudit 注入审计服务
func (s *commentService) SetAudit(audit AuditService) {
	s.audit = audit
}

// NewCommentService 创建评论服务
func NewCommentService(
	db *gorm.DB,
	commentRepo repository.CommentRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
	subRepo repository.SubscriptionRepository,
	notifier Notifier,
	likeRepo ...repository.LikeRepository,
) CommentService {
	var lr repository.LikeRepository
	if len(likeRepo) > 0 {
		lr = likeRepo[0]
	}
	return &commentService{
		db:          db,
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
		subRepo:     subRepo,
		likeRepo:    lr,
		notifier:    notifier,
		logger:      slog.Default(),
	}
}

// Create 创建评论（主楼层或楼中楼回复）
func (s *commentService) Create(ctx context.Context, postID, userID, parentID uint64, content string) (*model.Comment, error) {
	if content == "" {
		return nil, apperr.ErrBadRequest
	}
	// 校验帖子存在且未锁定
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if post == nil {
		return nil, apperr.ErrNotFound
	}
	if post.Status == model.PostStatusLocked {
		return nil, apperr.New(40302, 400, "帖子已锁定，无法评论")
	}
	// 校验父评论存在（若指定）
	if parentID > 0 {
		parent, err := s.commentRepo.GetByID(ctx, parentID)
		if err != nil {
			return nil, apperr.ErrInternal
		}
		if parent == nil || parent.PostID != postID {
			return nil, apperr.New(40402, 404, "父评论不存在")
		}
	}

	var c *model.Comment
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 锁帖分配楼层
		floor, err := s.commentRepo.NextFloor(ctx, tx, postID)
		if err != nil {
			return err
		}
		c = &model.Comment{
			PostID:   postID,
			UserID:   userID,
			ParentID: nilIfZero(parentID),
			Content:  content,
			Floor:    floor,
		}
		if err := s.commentRepo.Create(ctx, tx, c); err != nil {
			return err
		}
		// 更新帖子回复元信息（reply_count +1, last_reply_at, last_reply_user_id）
		if err := s.postRepo.UpdateReplyMeta(ctx, tx, postID, userID, time.Now()); err != nil {
			return err
		}
		// 评论者自动订阅该帖子，供 Plan 6 通知系统使用（幂等）
		if _, err := s.subRepo.SubscribePost(ctx, tx, userID, postID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		s.logger.Error("create comment tx failed", "error", err)
		return nil, apperr.ErrInternal
	}

	// 事务外异步触发通知，失败不影响评论
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("notifier panic", "error", r)
			}
		}()
		s.notifier.OnCommentCreated(context.Background(), postID, userID, c.ID)
	}()
	if c != nil {
		s.attachCommentAuthors(ctx, []*model.Comment{c})
	}
	return c, nil
}

// attachCommentAuthors 批量填充评论作者，避免列表 N+1。
func (s *commentService) attachCommentAuthors(ctx context.Context, list []*model.Comment) {
	if len(list) == 0 || s.userRepo == nil {
		return
	}
	uidSet := make(map[uint64]struct{}, len(list))
	for _, c := range list {
		if c.UserID != 0 {
			uidSet[c.UserID] = struct{}{}
		}
	}
	uids := make([]uint64, 0, len(uidSet))
	for id := range uidSet {
		uids = append(uids, id)
	}
	users, err := s.userRepo.GetByIDs(ctx, uids)
	if err != nil {
		s.logger.Warn("load comment authors failed", "error", err)
		return
	}
	for _, c := range list {
		c.Author = users[c.UserID]
	}
}

// Delete 删除评论（作者本人或版主及以上）
func (s *commentService) Delete(ctx context.Context, userID, commentID uint64) error {
	c, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return apperr.ErrInternal
	}
	if c == nil {
		return apperr.ErrNotFound
	}
	if c.UserID != userID {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return apperr.ErrInternal
		}
		if user == nil || user.Role < model.RoleMod {
			return apperr.ErrForbidden
		}
	}
	if err := s.commentRepo.Delete(ctx, commentID); err != nil {
		return apperr.ErrInternal
	}
	// 落审计：target_type 用 post（spec 仅定义 4 类），target_id 用帖子 ID，
	// action=comment.delete 区分；detail 记录被删评论快照
	if s.audit != nil {
		s.audit.LogAsync(
			userID,
			model.AuditActionCommentDelete,
			model.AuditTargetPost,
			c.PostID,
			toJSON(c),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

// ListByPost 分页列出帖子主楼层评论
func (s *commentService) ListByPost(ctx context.Context, postID, viewerID uint64, page, size int) ([]*model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	list, total, err := s.commentRepo.ListByPost(ctx, postID, page, size)
	if err != nil {
		return nil, 0, err
	}
	s.attachCommentAuthors(ctx, list)
	s.attachCommentMeta(ctx, list, viewerID, true)
	return list, total, nil
}

// ListReplies 分页列出楼中楼回复
func (s *commentService) ListReplies(ctx context.Context, parentID, viewerID uint64, page, size int) ([]*model.Comment, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	list, total, err := s.commentRepo.ListReplies(ctx, parentID, page, size)
	if err != nil {
		return nil, 0, err
	}
	s.attachCommentAuthors(ctx, list)
	s.attachCommentMeta(ctx, list, viewerID, false)
	return list, total, nil
}

// attachCommentMeta 批量填充当前用户点赞状态与主楼层回复数。
func (s *commentService) attachCommentMeta(ctx context.Context, list []*model.Comment, viewerID uint64, withReplyCount bool) {
	if len(list) == 0 {
		return
	}
	if viewerID > 0 && s.likeRepo != nil {
		for _, c := range list {
			if liked, err := s.likeRepo.IsCommentLiked(ctx, viewerID, c.ID); err == nil {
				c.Liked = liked
			}
		}
	}
	if withReplyCount {
		ids := make([]uint64, 0, len(list))
		for _, c := range list {
			ids = append(ids, c.ID)
		}
		counts, err := s.commentRepo.CountRepliesByParents(ctx, ids)
		if err != nil {
			s.logger.Warn("count comment replies failed", "error", err)
			return
		}
		for _, c := range list {
			c.ReplyCount = counts[c.ID]
		}
	}
}

// nilIfZero 当 v 为 0 时返回 nil，否则返回 &v
func nilIfZero(v uint64) *uint64 {
	if v == 0 {
		return nil
	}
	return &v
}
