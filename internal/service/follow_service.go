package service

import (
	"context"
	"log/slog"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// FollowService 关注关系服务
type FollowService interface {
	// Follow 关注用户，幂等。返回目标用户的粉丝数。
	Follow(ctx context.Context, followerID, followeeID uint64) (int64, error)
	// Unfollow 取消关注，幂等。返回目标用户的粉丝数。
	Unfollow(ctx context.Context, followerID, followeeID uint64) (int64, error)
	IsFollowing(ctx context.Context, followerID, followeeID uint64) (bool, error)
	Counts(ctx context.Context, userID uint64) (followers, following int64, err error)
	// Followers 粉丝列表（关注该用户的人）
	Followers(ctx context.Context, userID uint64, page, size int) ([]*model.User, int64, error)
	// Following 该用户关注的人
	Following(ctx context.Context, userID uint64, page, size int) ([]*model.User, int64, error)
}

type followService struct {
	followRepo repository.FollowRepository
	userRepo   repository.UserRepository
	notifyRepo repository.NotificationRepository
	logger     *slog.Logger
}

// NewFollowService 创建关注服务。notifyRepo 可选，未注入时不发送关注通知。
func NewFollowService(followRepo repository.FollowRepository, userRepo repository.UserRepository, notifyRepo ...repository.NotificationRepository) FollowService {
	var nr repository.NotificationRepository
	if len(notifyRepo) > 0 {
		nr = notifyRepo[0]
	}
	return &followService{
		followRepo: followRepo,
		userRepo:   userRepo,
		notifyRepo: nr,
		logger:     slog.Default(),
	}
}

func (s *followService) Follow(ctx context.Context, followerID, followeeID uint64) (int64, error) {
	if followerID == followeeID {
		return 0, apperr.New(40002, 400, "不能关注自己")
	}
	target, err := s.userRepo.GetByID(ctx, followeeID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if target == nil {
		return 0, apperr.ErrNotFound
	}
	inserted, err := s.followRepo.Follow(ctx, followerID, followeeID)
	if err != nil {
		s.logger.Error("follow failed", "error", err, "follower", followerID, "followee", followeeID)
		return 0, apperr.ErrInternal
	}
	if inserted && s.notifyRepo != nil {
		n := &model.Notification{
			UserID:     followeeID,
			Type:       model.NotificationTypeFollow,
			ActorID:    &followerID,
			TargetType: model.NotificationTargetUser,
			TargetID:   followerID,
		}
		if err := s.notifyRepo.Create(ctx, n); err != nil {
			s.logger.Warn("create follow notification failed", "error", err, "follower", followerID, "followee", followeeID)
		}
	}
	count, err := s.followRepo.CountFollowers(ctx, followeeID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	return count, nil
}

func (s *followService) Unfollow(ctx context.Context, followerID, followeeID uint64) (int64, error) {
	if followerID == followeeID {
		return 0, apperr.New(40002, 400, "不能取消关注自己")
	}
	target, err := s.userRepo.GetByID(ctx, followeeID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	if target == nil {
		return 0, apperr.ErrNotFound
	}
	if _, err := s.followRepo.Unfollow(ctx, followerID, followeeID); err != nil {
		s.logger.Error("unfollow failed", "error", err, "follower", followerID, "followee", followeeID)
		return 0, apperr.ErrInternal
	}
	count, err := s.followRepo.CountFollowers(ctx, followeeID)
	if err != nil {
		return 0, apperr.ErrInternal
	}
	return count, nil
}

func (s *followService) IsFollowing(ctx context.Context, followerID, followeeID uint64) (bool, error) {
	if followerID == 0 || followeeID == 0 {
		return false, nil
	}
	ok, err := s.followRepo.IsFollowing(ctx, followerID, followeeID)
	if err != nil {
		return false, apperr.ErrInternal
	}
	return ok, nil
}

func (s *followService) Counts(ctx context.Context, userID uint64) (int64, int64, error) {
	followers, err := s.followRepo.CountFollowers(ctx, userID)
	if err != nil {
		return 0, 0, apperr.ErrInternal
	}
	following, err := s.followRepo.CountFollowing(ctx, userID)
	if err != nil {
		return 0, 0, apperr.ErrInternal
	}
	return followers, following, nil
}

func (s *followService) Followers(ctx context.Context, userID uint64, page, size int) ([]*model.User, int64, error) {
	page, size = normalizePage(page, size, 20, 50)
	target, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	if target == nil {
		return nil, 0, apperr.ErrNotFound
	}
	ids, total, err := s.followRepo.Followers(ctx, userID, page, size)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	return s.loadUsers(ctx, ids), total, nil
}

func (s *followService) Following(ctx context.Context, userID uint64, page, size int) ([]*model.User, int64, error) {
	page, size = normalizePage(page, size, 20, 50)
	target, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	if target == nil {
		return nil, 0, apperr.ErrNotFound
	}
	ids, total, err := s.followRepo.Following(ctx, userID, page, size)
	if err != nil {
		return nil, 0, apperr.ErrInternal
	}
	return s.loadUsers(ctx, ids), total, nil
}

// loadUsers 按 ID 顺序返回用户并填充关注统计；缺失用户跳过。
func (s *followService) loadUsers(ctx context.Context, ids []uint64) []*model.User {
	out := make([]*model.User, 0, len(ids))
	if len(ids) == 0 {
		return out
	}
	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		s.logger.Warn("load follow users failed", "error", err)
		return out
	}
	for _, id := range ids {
		u := users[id]
		if u == nil {
			continue
		}
		u.Self = false
		if c, err := s.followRepo.CountFollowers(ctx, id); err == nil {
			u.FollowersCount = int(c)
		}
		if c, err := s.followRepo.CountFollowing(ctx, id); err == nil {
			u.FollowingCount = int(c)
		}
		out = append(out, u)
	}
	return out
}

// normalizePage 统一分页参数：page>=1、1<=size<=maxSize。
func normalizePage(page, size, defaultSize, maxSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > maxSize {
		size = defaultSize
	}
	return page, size
}
