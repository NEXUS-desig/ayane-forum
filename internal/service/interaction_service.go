package service

import (
	"context"
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// InteractionService 点赞 / 收藏 / 订阅统一入口。
// 点赞、收藏写入关系表后，事务内同步调整 posts / comments 的冗余计数；
// 仅本次实际新增点赞/收藏时才调整计数，保证幂等。
type InteractionService interface {
	// 点赞
	LikePost(ctx context.Context, userID, postID uint64) error
	UnlikePost(ctx context.Context, userID, postID uint64) error
	LikeComment(ctx context.Context, userID, commentID uint64) error
	UnlikeComment(ctx context.Context, userID, commentID uint64) error

	// 收藏
	FavoritePost(ctx context.Context, userID, postID uint64) error
	UnfavoritePost(ctx context.Context, userID, postID uint64) error
	ListFavorites(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)

	// 订阅
	SubscribeCategory(ctx context.Context, userID, categoryID uint64) error
	UnsubscribeCategory(ctx context.Context, userID, categoryID uint64) error
	SubscribePost(ctx context.Context, userID, postID uint64) error
	UnsubscribePost(ctx context.Context, userID, postID uint64) error
	ListSubscribedPosts(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error)

	// SetExpService 注入经验服务（可选依赖，未注入则不加经验）
	SetExpService(exp ExpService)
}

type interactionService struct {
	db          *gorm.DB
	likeRepo    repository.LikeRepository
	favRepo     repository.FavoriteRepository
	subRepo     repository.SubscriptionRepository
	postRepo    repository.PostRepository
	commentRepo repository.CommentRepository
	catRepo     repository.CategoryRepository
	userRepo    repository.UserRepository
	notifier    Notifier
	logger      *slog.Logger
	expSvc      ExpService
}

// SetExpService 注入经验服务
func (s *interactionService) SetExpService(exp ExpService) {
	s.expSvc = exp
}

func NewInteractionService(
	db *gorm.DB,
	likeRepo repository.LikeRepository,
	favRepo repository.FavoriteRepository,
	subRepo repository.SubscriptionRepository,
	postRepo repository.PostRepository,
	commentRepo repository.CommentRepository,
	catRepo repository.CategoryRepository,
	notifier Notifier,
	userRepo ...repository.UserRepository,
) InteractionService {
	var ur repository.UserRepository
	if len(userRepo) > 0 {
		ur = userRepo[0]
	}
	return &interactionService{
		db:          db,
		likeRepo:    likeRepo,
		favRepo:     favRepo,
		subRepo:     subRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		catRepo:     catRepo,
		userRepo:    ur,
		notifier:    notifier,
		logger:      slog.Default(),
	}
}

// attachPostListMeta 为收藏/订阅列表批量补充作者与版块信息。
func (s *interactionService) attachPostListMeta(ctx context.Context, list []*model.Post) {
	if len(list) == 0 {
		return
	}
	// 一次拉取全部版块，避免按帖逐条查询（N+1）
	catCache := make(map[uint64]*model.Category)
	if s.catRepo != nil {
		if cats, err := s.catRepo.List(ctx); err == nil {
			for _, c := range cats {
				catCache[c.ID] = c
			}
		}
	}
	uidSet := make(map[uint64]struct{})
	for _, p := range list {
		if s.userRepo != nil && p.UserID != 0 {
			uidSet[p.UserID] = struct{}{}
		}
		if p.Category != nil {
			continue
		}
		if cat, ok := catCache[p.CategoryID]; ok && cat != nil {
			p.Category = cat
		}
	}
	if s.userRepo == nil || len(uidSet) == 0 {
		return
	}
	ids := make([]uint64, 0, len(uidSet))
	for id := range uidSet {
		ids = append(ids, id)
	}
	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return
	}
	for _, p := range list {
		if u, ok := users[p.UserID]; ok {
			p.Author = u
		}
	}
}

// LikePost 点赞帖子。事务内：写 post_likes -> 若新插入则 posts.like_count +1。
// 仅本次新增且点赞者非作者时，事务外异步触发 OnPostLiked 通知（避免自赞通知）。
func (s *interactionService) LikePost(ctx context.Context, userID, postID uint64) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		s.logger.Error("get post failed", "error", err, "post_id", postID)
		return apperr.ErrInternal
	}
	if post == nil {
		return apperr.ErrNotFound
	}
	inserted := false
	err = s.db.Transaction(func(tx *gorm.DB) error {
		ok, err := s.likeRepo.LikePost(ctx, tx, userID, postID)
		if err != nil {
			return err
		}
		inserted = ok
		if ok {
			if err := s.postRepo.IncrementCount(ctx, tx, postID, "like_count", 1); err != nil {
				return err
			}
			// 每位点赞者首次点赞给作者 +2 经验（自赞不计；取消不扣；同一人重复点赞由唯一索引去重，ref 含点赞者 ID）
			if userID != post.UserID && s.expSvc != nil {
				if _, err := s.expSvc.AwardTx(ctx, tx, post.UserID, 2, model.ExpReasonPostLiked, fmt.Sprintf("%d:%d", postID, userID)); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("like post tx failed", "error", err, "post_id", postID, "user_id", userID)
		return apperr.ErrInternal
	}
	if inserted && userID != post.UserID {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					s.logger.Error("notifier panic", "error", r)
				}
			}()
			s.notifier.OnPostLiked(context.Background(), postID, userID)
		}()
	}
	return nil
}

// UnlikePost 取消点赞帖子。事务内：删 post_likes -> 若实际删除则 posts.like_count -1。
func (s *interactionService) UnlikePost(ctx context.Context, userID, postID uint64) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		deleted, err := s.likeRepo.UnlikePost(ctx, tx, userID, postID)
		if err != nil {
			return err
		}
		if deleted {
			if err := s.postRepo.IncrementCount(ctx, tx, postID, "like_count", -1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("unlike post tx failed", "error", err, "post_id", postID, "user_id", userID)
		return apperr.ErrInternal
	}
	return nil
}

// LikeComment 点赞评论。事务内：写 comment_likes -> 若新插入则 comments.like_count +1。
// 评论点赞不触发通知（spec §4.6 仅规定帖子点赞触发通知）。
func (s *interactionService) LikeComment(ctx context.Context, userID, commentID uint64) error {
	c, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		s.logger.Error("get comment failed", "error", err, "comment_id", commentID)
		return apperr.ErrInternal
	}
	if c == nil {
		return apperr.ErrNotFound
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		ok, err := s.likeRepo.LikeComment(ctx, tx, userID, commentID)
		if err != nil {
			return err
		}
		if ok {
			if err := s.commentRepo.IncrementCount(ctx, tx, commentID, "like_count", 1); err != nil {
				return err
			}
			// 每位点赞者首次点赞给评论作者 +1 经验（自赞不计；取消不扣；同一人重复点赞由唯一索引去重，ref 含点赞者 ID）
			if userID != c.UserID && s.expSvc != nil {
				if _, err := s.expSvc.AwardTx(ctx, tx, c.UserID, 1, model.ExpReasonCommentLiked, fmt.Sprintf("%d:%d", commentID, userID)); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("like comment tx failed", "error", err, "comment_id", commentID, "user_id", userID)
		return apperr.ErrInternal
	}
	return nil
}

// UnlikeComment 取消点赞评论。事务内：删 comment_likes -> 若实际删除则 comments.like_count -1。
func (s *interactionService) UnlikeComment(ctx context.Context, userID, commentID uint64) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		deleted, err := s.likeRepo.UnlikeComment(ctx, tx, userID, commentID)
		if err != nil {
			return err
		}
		if deleted {
			if err := s.commentRepo.IncrementCount(ctx, tx, commentID, "like_count", -1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("unlike comment tx failed", "error", err, "comment_id", commentID, "user_id", userID)
		return apperr.ErrInternal
	}
	return nil
}

// FavoritePost 收藏帖子。事务内：写 post_favorites -> 若新插入则 posts.favorite_count +1。
// 收藏不产生通知（spec §4.6）。
func (s *interactionService) FavoritePost(ctx context.Context, userID, postID uint64) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		s.logger.Error("get post failed", "error", err, "post_id", postID)
		return apperr.ErrInternal
	}
	if post == nil {
		return apperr.ErrNotFound
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		ok, err := s.favRepo.Favorite(ctx, tx, userID, postID)
		if err != nil {
			return err
		}
		if ok {
			if err := s.postRepo.IncrementCount(ctx, tx, postID, "favorite_count", 1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("favorite post tx failed", "error", err, "post_id", postID, "user_id", userID)
		return apperr.ErrInternal
	}
	return nil
}

// UnfavoritePost 取消收藏。事务内：删 post_favorites -> 若实际删除则 posts.favorite_count -1。
func (s *interactionService) UnfavoritePost(ctx context.Context, userID, postID uint64) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		deleted, err := s.favRepo.Unfavorite(ctx, tx, userID, postID)
		if err != nil {
			return err
		}
		if deleted {
			if err := s.postRepo.IncrementCount(ctx, tx, postID, "favorite_count", -1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.logger.Error("unfavorite post tx failed", "error", err, "post_id", postID, "user_id", userID)
		return apperr.ErrInternal
	}
	return nil
}

func (s *interactionService) ListFavorites(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.favRepo.ListByUser(ctx, userID, page, size)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range list {
		p.Favorited = true
	}
	s.attachPostListMeta(ctx, list)
	return list, total, nil
}

func (s *interactionService) SubscribeCategory(ctx context.Context, userID, categoryID uint64) error {
	cat, err := s.catRepo.GetByID(ctx, categoryID)
	if err != nil {
		s.logger.Error("get category failed", "error", err, "category_id", categoryID)
		return apperr.ErrInternal
	}
	if cat == nil {
		return apperr.New(40401, 404, "版块不存在")
	}
	_, err = s.subRepo.SubscribeCategory(ctx, nil, userID, categoryID)
	if err != nil {
		s.logger.Error("subscribe category failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

func (s *interactionService) UnsubscribeCategory(ctx context.Context, userID, categoryID uint64) error {
	_, err := s.subRepo.UnsubscribeCategory(ctx, userID, categoryID)
	if err != nil {
		s.logger.Error("unsubscribe category failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

func (s *interactionService) SubscribePost(ctx context.Context, userID, postID uint64) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		s.logger.Error("get post failed", "error", err, "post_id", postID)
		return apperr.ErrInternal
	}
	if post == nil {
		return apperr.ErrNotFound
	}
	_, err = s.subRepo.SubscribePost(ctx, nil, userID, postID)
	if err != nil {
		s.logger.Error("subscribe post failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

func (s *interactionService) UnsubscribePost(ctx context.Context, userID, postID uint64) error {
	_, err := s.subRepo.UnsubscribePost(ctx, userID, postID)
	if err != nil {
		s.logger.Error("unsubscribe post failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

func (s *interactionService) ListSubscribedPosts(ctx context.Context, userID uint64, page, size int) ([]*model.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.subRepo.ListSubscribedPosts(ctx, userID, page, size)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range list {
		p.Subscribed = true
	}
	s.attachPostListMeta(ctx, list)
	return list, total, nil
}
