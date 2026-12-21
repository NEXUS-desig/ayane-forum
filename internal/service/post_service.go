package service

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// PostService 帖子服务接口
type PostService interface {
	Create(ctx context.Context, userID, catID uint64, title, content string) (*model.Post, error)
	Update(ctx context.Context, userID, postID uint64, title, content string) error
	Delete(ctx context.Context, userID, postID uint64) error
	Get(ctx context.Context, postID uint64, viewerID uint64) (*model.Post, error)
	ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error)
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)
	ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error)
	// ListFeed 动态流：latest / hot / following
	ListFeed(ctx context.Context, viewerID uint64, scope string, page, size int) ([]*model.Post, int64, error)
	UpdateStatus(ctx context.Context, operatorID, postID uint64, status int8) error
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
	// SetExpService 注入经验服务（可选依赖，未注入则不加经验）
	SetExpService(exp ExpService)
}

type postService struct {
	db       *gorm.DB
	postRepo repository.PostRepository
	catRepo  repository.CategoryRepository
	userRepo repository.UserRepository
	subRepo  repository.SubscriptionRepository
	likeRepo repository.LikeRepository
	favRepo  repository.FavoriteRepository
	rdb      *redis.Client
	viewSem  chan struct{}
	logger   *slog.Logger
	audit    AuditService
	expSvc   ExpService
}

// SetAudit 注入审计服务
func (s *postService) SetAudit(audit AuditService) {
	s.audit = audit
}

// SetExpService 注入经验服务
func (s *postService) SetExpService(exp ExpService) {
	s.expSvc = exp
}

// NewPostService 创建帖子服务
func NewPostService(db *gorm.DB, postRepo repository.PostRepository, catRepo repository.CategoryRepository, userRepo repository.UserRepository, subRepo repository.SubscriptionRepository, likeRepo repository.LikeRepository, favRepo repository.FavoriteRepository, rdb *redis.Client) PostService {
	return &postService{
		db:       db,
		postRepo: postRepo,
		catRepo:  catRepo,
		userRepo: userRepo,
		subRepo:  subRepo,
		likeRepo: likeRepo,
		favRepo:  favRepo,
		rdb:      rdb,
		viewSem:  make(chan struct{}, 128),
		logger:   slog.Default(),
	}
}

// validatePostContent 校验标题/正文长度（与 handler 的 binding 规则一致）
func validatePostContent(title, content string) error {
	if title == "" || content == "" {
		return apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(title) > 100 {
		return apperr.New(40001, 400, "标题过长（最多 100 字）")
	}
	return nil
}

func (s *postService) Create(ctx context.Context, userID, catID uint64, title, content string) (*model.Post, error) {
	if err := validatePostContent(title, content); err != nil {
		return nil, err
	}
	// 校验版块存在
	cat, err := s.catRepo.GetByID(ctx, catID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if cat == nil {
		return nil, apperr.New(40401, 404, "版块不存在")
	}

	var post *model.Post
	err = s.db.Transaction(func(tx *gorm.DB) error {
		p := &model.Post{
			CategoryID:  catID,
			UserID:      userID,
			Title:       title,
			Content:     content,
			LastReplyAt: time.Now(),
		}
		if err := s.postRepo.Create(ctx, tx, p); err != nil {
			return err
		}
		if err := s.catRepo.IncrementCount(ctx, tx, catID, 1); err != nil {
			return err
		}
		if err := s.userRepo.IncrementCount(ctx, tx, userID, "post_count", 1); err != nil {
			return err
		}
		// 发帖者自动订阅自己的帖子，供 Plan 6 通知系统使用
		if _, err := s.subRepo.SubscribePost(ctx, tx, userID, p.ID); err != nil {
			return err
		}
		// 发帖经验 +10（ref_id=post_id，唯一索引防重复）
		if s.expSvc != nil {
			if _, err := s.expSvc.AwardTx(ctx, tx, userID, 10, model.ExpReasonPostCreate, strconv.FormatUint(p.ID, 10)); err != nil {
				return err
			}
		}
		post = p
		return nil
	})
	if err != nil {
		s.logger.Error("create post tx failed", "error", err)
		return nil, apperr.ErrInternal
	}
	if post != nil {
		s.attachPostMeta(ctx, []*model.Post{post})
	}
	return post, nil
}

// attachPostMeta 批量填充作者/版块/最后回复人，避免列表接口 N+1。
func (s *postService) attachPostMeta(ctx context.Context, posts []*model.Post) {
	if len(posts) == 0 {
		return
	}
	if s.userRepo != nil {
		uidSet := make(map[uint64]struct{}, len(posts)*2)
		for _, p := range posts {
			if p.UserID != 0 {
				uidSet[p.UserID] = struct{}{}
			}
			if p.LastReplyUserID != nil {
				uidSet[*p.LastReplyUserID] = struct{}{}
			}
		}
		uids := make([]uint64, 0, len(uidSet))
		for id := range uidSet {
			uids = append(uids, id)
		}
		users, err := s.userRepo.GetByIDs(ctx, uids)
		if err != nil {
			s.logger.Warn("load post authors failed", "error", err)
		} else {
			for _, p := range posts {
				p.Author = users[p.UserID]
				if p.LastReplyUserID != nil {
					p.LastReplyUser = users[*p.LastReplyUserID]
				}
			}
		}
	}
	if s.catRepo != nil {
		cats, err := s.catRepo.List(ctx)
		if err != nil {
			s.logger.Warn("load categories for posts failed", "error", err)
			return
		}
		byID := make(map[uint64]*model.Category, len(cats))
		for _, c := range cats {
			byID[c.ID] = c
		}
		for _, p := range posts {
			p.Category = byID[p.CategoryID]
			if c := byID[p.CategoryID]; c != nil {
				p.Circle = &model.Circle{ID: c.ID, Name: c.Name, Color: c.Color}
			}
		}
	}
}

func (s *postService) Update(ctx context.Context, userID, postID uint64, title, content string) error {
	if err := validatePostContent(title, content); err != nil {
		return err
	}
	p, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return apperr.ErrInternal
	}
	if p == nil {
		return apperr.ErrNotFound
	}
	if p.UserID != userID {
		return apperr.ErrForbidden
	}
	return s.postRepo.Update(ctx, postID, title, content)
}

func (s *postService) Delete(ctx context.Context, userID, postID uint64) error {
	p, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return apperr.ErrInternal
	}
	if p == nil {
		return apperr.ErrNotFound
	}
	// 作者或管理员可删
	if p.UserID != userID {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return apperr.ErrInternal
		}
		if user == nil || user.Role < model.RoleAdmin {
			return apperr.ErrForbidden
		}
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.postRepo.Delete(ctx, tx, postID); err != nil {
			return err
		}
		// 版块和用户计数 -1
		if err := s.catRepo.IncrementCount(ctx, tx, p.CategoryID, -1); err != nil {
			return err
		}
		if err := s.userRepo.IncrementCount(ctx, tx, p.UserID, "post_count", -1); err != nil {
			return err
		}
		return nil
	}); err != nil {
		s.logger.Error("delete post tx failed", "error", err)
		return apperr.ErrInternal
	}
	// 落审计日志（异步，非阻塞），detail 记录被删帖子快照
	if s.audit != nil {
		s.audit.LogAsync(
			userID,
			model.AuditActionPostDelete,
			model.AuditTargetPost,
			postID,
			toJSON(p),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

func (s *postService) Get(ctx context.Context, postID uint64, viewerID uint64) (*model.Post, error) {
	p, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if p == nil {
		return nil, apperr.ErrNotFound
	}
	// 填充当前用户的互动状态
	if viewerID > 0 {
		if s.likeRepo != nil {
			if liked, err := s.likeRepo.IsPostLiked(ctx, viewerID, postID); err == nil {
				p.Liked = liked
			}
		}
		if s.favRepo != nil {
			if fav, err := s.favRepo.IsFavorited(ctx, viewerID, postID); err == nil {
				p.Favorited = fav
			}
		}
		if s.subRepo != nil {
			if sub, err := s.subRepo.IsPostSubscribed(ctx, viewerID, postID); err == nil {
				p.Subscribed = sub
			}
		}
	}
	// 浏览计数：Redis 限流，5 分钟内同一用户重复访问只计一次。
	// 使用有界信号量异步执行，避免高并发下无限制堆积 goroutine。
	if viewerID > 0 && s.rdb != nil {
		select {
		case s.viewSem <- struct{}{}:
			go func() {
				defer func() { <-s.viewSem }()
				vctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				s.incrementView(vctx, postID, viewerID)
			}()
		default:
			// 队列已满则跳过本次计数，不影响主流程
		}
	}
	s.attachPostMeta(ctx, []*model.Post{p})
	return p, nil
}

func (s *postService) incrementView(ctx context.Context, postID, userID uint64) {
	key := viewLockKey(userID, postID)
	set, err := s.rdb.SetNX(ctx, key, 1, 5*time.Minute).Result()
	if err != nil {
		s.logger.Warn("view lock failed", "error", err)
		return
	}
	if !set {
		return // 已锁，不计
	}
	if err := s.postRepo.IncrementCount(ctx, nil, postID, "view_count", 1); err != nil {
		s.logger.Warn("increment view_count failed", "error", err)
	}
}

func viewLockKey(userID, postID uint64) string {
	return fmt.Sprintf("view_lock:%d:%d", userID, postID)
}

func (s *postService) ListByCategory(ctx context.Context, catID uint64, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.postRepo.ListByCategory(ctx, catID, page, size)
	if err != nil {
		return nil, 0, err
	}
	s.attachPostMeta(ctx, list)
	return list, total, nil
}

func (s *postService) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.postRepo.ListByUser(ctx, userID, page, size)
	if err != nil {
		return nil, 0, err
	}
	s.attachPostMeta(ctx, list)
	return list, total, nil
}

func (s *postService) ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.postRepo.ListLatest(ctx, page, size)
	if err != nil {
		return nil, 0, err
	}
	s.attachPostMeta(ctx, list)
	return list, total, nil
}

// ListFeed 动态流。scope: latest 最新 / hot 近 30 天热门 / following 关注与圈子。
func (s *postService) ListFeed(ctx context.Context, viewerID uint64, scope string, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 10
	}
	var (
		list  []*model.Post
		total int64
		err   error
	)
	switch scope {
	case "", "latest":
		list, total, err = s.postRepo.ListFeedLatest(ctx, page, size)
	case "hot":
		list, total, err = s.postRepo.ListFeedHot(ctx, time.Now().AddDate(0, 0, -30), page, size)
	case "following":
		list, total, err = s.postRepo.ListFeedFollowing(ctx, viewerID, page, size)
	default:
		return nil, 0, apperr.ErrBadRequest
	}
	if err != nil {
		return nil, 0, err
	}
	s.attachPostMeta(ctx, list)
	return list, total, nil
}

func (s *postService) UpdateStatus(ctx context.Context, operatorID, postID uint64, status int8) error {
	user, err := s.userRepo.GetByID(ctx, operatorID)
	if err != nil {
		return apperr.ErrInternal
	}
	if user == nil || user.Role < model.RoleMod {
		return apperr.ErrForbidden
	}
	if status < model.PostStatusNormal || status > model.PostStatusEssence {
		return apperr.ErrBadRequest
	}
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return apperr.ErrInternal
	}
	if post == nil {
		return apperr.ErrNotFound
	}
	if err := s.postRepo.UpdateStatus(ctx, postID, status); err != nil {
		return apperr.ErrInternal
	}
	return nil
}
