package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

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
	UpdateStatus(ctx context.Context, operatorID, postID uint64, status int8) error
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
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
	logger   *slog.Logger
	audit    AuditService
}

// SetAudit 注入审计服务
func (s *postService) SetAudit(audit AuditService) {
	s.audit = audit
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
		logger:   slog.Default(),
	}
}

func (s *postService) Create(ctx context.Context, userID, catID uint64, title, content string) (*model.Post, error) {
	if title == "" || content == "" {
		return nil, apperr.ErrBadRequest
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
		post = p
		return nil
	})
	if err != nil {
		s.logger.Error("create post tx failed", "error", err)
		return nil, apperr.ErrInternal
	}
	return post, nil
}

func (s *postService) Update(ctx context.Context, userID, postID uint64, title, content string) error {
	if title == "" || content == "" {
		return apperr.ErrBadRequest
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
	// 浏览计数：Redis 限流，5 分钟内同一用户重复访问只计一次
	if viewerID > 0 {
		go s.incrementView(context.Background(), postID, viewerID)
	}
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
	return s.postRepo.ListByCategory(ctx, catID, page, size)
}

func (s *postService) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	return s.postRepo.ListByUser(ctx, userID, page, size)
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
	return s.postRepo.UpdateStatus(ctx, postID, status)
}
