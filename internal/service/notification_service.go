package service

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// NotificationService 通知服务，同时实现 Notifier 接口（供 CommentService / InteractionService 注入）
// 和通知查询接口（供 NotificationHandler 调用）
type NotificationService interface {
	Notifier
	GetUnreadList(ctx context.Context, userID uint64, page, size int) ([]*model.Notification, int64, error)
	MarkRead(ctx context.Context, userID, notificationID uint64) error
	MarkAllRead(ctx context.Context, userID uint64) error
	GetUnreadCount(ctx context.Context, userID uint64) (int64, error)
}

type notificationService struct {
	db         *gorm.DB
	notifyRepo repository.NotificationRepository
	postRepo   repository.PostRepository
	subRepo    repository.SubscriptionRepository
	logger     *slog.Logger
}

func NewNotificationService(
	db *gorm.DB,
	notifyRepo repository.NotificationRepository,
	postRepo repository.PostRepository,
	subRepo repository.SubscriptionRepository,
) NotificationService {
	return &notificationService{
		db:         db,
		notifyRepo: notifyRepo,
		postRepo:   postRepo,
		subRepo:    subRepo,
		logger:     slog.Default(),
	}
}

// OnCommentCreated 实现 Notifier 接口：帖子有新评论时，给所有订阅者（排除评论者）发 type=0 通知。
// 调用方（CommentService）已在 goroutine + recover 中调用本方法，此处同步执行即可。
func (s *notificationService) OnCommentCreated(ctx context.Context, postID, commenterID, commentID uint64) {
	subscribers, err := s.subRepo.GetSubscribers(ctx, postID)
	if err != nil {
		s.logger.Error("notify: get subscribers failed", "post_id", postID, "error", err)
		return
	}
	if len(subscribers) == 0 {
		return
	}
	list := make([]*model.Notification, 0, len(subscribers))
	for _, sub := range subscribers {
		if sub == commenterID {
			continue // 排除评论者自己
		}
		list = append(list, &model.Notification{
			UserID:     sub,
			Type:       model.NotificationTypeReply,
			ActorID:    &commenterID,
			TargetType: model.NotificationTargetComment,
			TargetID:   commentID,
		})
	}
	if len(list) == 0 {
		return
	}
	if err := s.notifyRepo.CreateInBatches(ctx, list); err != nil {
		s.logger.Error("notify: batch create notifications failed", "post_id", postID, "count", len(list), "error", err)
	}
}

// OnPostLiked 实现 Notifier 接口：帖子被点赞时，给帖子作者发 type=1 通知。
// 点赞者==作者时不发通知。
func (s *notificationService) OnPostLiked(ctx context.Context, postID, likerID uint64) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		s.logger.Error("notify: get post failed", "post_id", postID, "error", err)
		return
	}
	if post == nil {
		return
	}
	if post.UserID == likerID {
		return // 自己点赞己帖，不发通知
	}
	n := &model.Notification{
		UserID:     post.UserID,
		Type:       model.NotificationTypeLike,
		ActorID:    &likerID,
		TargetType: model.NotificationTargetPost,
		TargetID:   postID,
	}
	if err := s.notifyRepo.Create(ctx, n); err != nil {
		s.logger.Error("notify: create like notification failed", "post_id", postID, "error", err)
	}
}

// GetUnreadList 查询用户未读通知列表（分页）
func (s *notificationService) GetUnreadList(ctx context.Context, userID uint64, page, size int) ([]*model.Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	return s.notifyRepo.ListUnread(ctx, userID, page, size)
}

// MarkRead 标记单条通知已读，校验通知归属
func (s *notificationService) MarkRead(ctx context.Context, userID, notificationID uint64) error {
	n, err := s.notifyRepo.GetByID(ctx, notificationID)
	if err != nil {
		return apperr.ErrInternal
	}
	if n == nil {
		return apperr.ErrNotFound
	}
	if n.UserID != userID {
		return apperr.ErrForbidden
	}
	if n.Read {
		return nil // 已读，幂等返回
	}
	return s.notifyRepo.MarkRead(ctx, notificationID, userID)
}

// MarkAllRead 标记用户所有未读通知为已读
func (s *notificationService) MarkAllRead(ctx context.Context, userID uint64) error {
	return s.notifyRepo.MarkAllRead(ctx, userID)
}

// GetUnreadCount 返回用户未读通知数
func (s *notificationService) GetUnreadCount(ctx context.Context, userID uint64) (int64, error) {
	return s.notifyRepo.CountUnread(ctx, userID)
}
