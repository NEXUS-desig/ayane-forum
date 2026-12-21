package service

import (
	"context"
	"log/slog"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// ProfileStats 公开主页统计
type ProfileStats struct {
	Posts         int64 `json:"posts"`
	Comments      int64 `json:"comments"`
	LikesReceived int64 `json:"likes_received"`
}

// PublicProfile 公开用户主页数据
type PublicProfile struct {
	User        *model.User   `json:"user"`
	IsFollowing bool          `json:"is_following"`
	IsSelf      bool          `json:"is_self"`
	Stats       ProfileStats  `json:"stats"`
	RecentPosts []*model.Post `json:"recent_posts"`
}

// ProfileService 公开用户主页服务
type ProfileService interface {
	GetPublic(ctx context.Context, viewerID, targetID uint64) (*PublicProfile, error)
	ListPosts(ctx context.Context, targetID uint64, page, size int) ([]*model.Post, int64, error)
}

type profileService struct {
	userRepo    repository.UserRepository
	followRepo  repository.FollowRepository
	postRepo    repository.PostRepository
	commentRepo repository.CommentRepository
	postSvc     PostService
	logger      *slog.Logger
}

// NewProfileService 创建公开主页服务。postSvc 用于复用帖子列表的 author/category 填充。
func NewProfileService(
	userRepo repository.UserRepository,
	followRepo repository.FollowRepository,
	postRepo repository.PostRepository,
	commentRepo repository.CommentRepository,
	postSvc PostService,
) ProfileService {
	return &profileService{
		userRepo:    userRepo,
		followRepo:  followRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		postSvc:     postSvc,
		logger:      slog.Default(),
	}
}

// GetPublic 返回公开用户主页：公开用户信息 + 关注关系 + 统计 + 最近帖子。
func (s *profileService) GetPublic(ctx context.Context, viewerID, targetID uint64) (*PublicProfile, error) {
	u, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	if u == nil {
		return nil, apperr.ErrNotFound
	}
	// 公开接口绝不输出邮箱：保持 Self=false，由 User.MarshalJSON 隐藏 email。
	u.Self = false

	followers, err := s.followRepo.CountFollowers(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	following, err := s.followRepo.CountFollowing(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	u.FollowersCount = int(followers)
	u.FollowingCount = int(following)
	// 等级进度（与 /api/checkin/status 的 next_level_exp / progress 口径一致）
	nextExp := NextLevelExp(u.Exp)
	progress := LevelProgress(u.Exp)
	u.NextLevelExp = &nextExp
	u.Progress = &progress

	posts, err := s.postRepo.CountByUser(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	comments, err := s.commentRepo.CountByUser(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	postLikes, err := s.postRepo.SumLikesByUser(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	commentLikes, err := s.commentRepo.SumLikesByUser(ctx, targetID)
	if err != nil {
		return nil, apperr.ErrInternal
	}

	isSelf := viewerID != 0 && viewerID == targetID
	isFollowing := false
	if viewerID != 0 && !isSelf {
		isFollowing, err = s.followRepo.IsFollowing(ctx, viewerID, targetID)
		if err != nil {
			return nil, apperr.ErrInternal
		}
	}

	recent := make([]*model.Post, 0, 5)
	if s.postSvc != nil {
		list, _, err := s.postSvc.ListByUser(ctx, targetID, 1, 5)
		if err != nil {
			return nil, err
		}
		if list != nil {
			recent = list
		}
	} else {
		list, err := s.postRepo.ListRecentByUser(ctx, targetID, 5)
		if err != nil {
			return nil, apperr.ErrInternal
		}
		if list != nil {
			recent = list
		}
	}

	return &PublicProfile{
		User:        u,
		IsFollowing: isFollowing,
		IsSelf:      isSelf,
		Stats: ProfileStats{
			Posts:         posts,
			Comments:      comments,
			LikesReceived: postLikes + commentLikes,
		},
		RecentPosts: recent,
	}, nil
}

// ListPosts 用户帖子分页列表（公开）。
func (s *profileService) ListPosts(ctx context.Context, targetID uint64, page, size int) ([]*model.Post, int64, error) {
	u, err := s.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	if u == nil {
		return nil, 0, apperr.ErrNotFound
	}
	page, size = normalizePage(page, size, 20, 50)
	if s.postSvc != nil {
		return s.postSvc.ListByUser(ctx, targetID, page, size)
	}
	list, total, err := s.postRepo.ListByUser(ctx, targetID, page, size)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	return list, total, nil
}
