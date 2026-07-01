package service

import (
	"context"
	"log/slog"
)

// Notifier 评论/点赞等事件触发通知的接口。
// Plan 6 的 notification_service 会提供真实实现，本接口供其他 service 依赖。
type Notifier interface {
	// OnCommentCreated 帖子有新评论时调用
	// postID: 被评论的帖子
	// commenterID: 评论者
	// commentID: 新评论 ID
	OnCommentCreated(ctx context.Context, postID, commenterID, commentID uint64)
	// OnPostLiked 帖子被点赞时调用
	OnPostLiked(ctx context.Context, postID, likerID uint64)
}

// NoopNotifier 不做任何事，用于 Plan 4/5 占位，Plan 6 替换为真实实现
type NoopNotifier struct {
	Logger *slog.Logger
}

func (n *NoopNotifier) OnCommentCreated(ctx context.Context, postID, commenterID, commentID uint64) {
	if n.Logger != nil {
		n.Logger.Debug("noop notify: comment created", "post_id", postID, "commenter", commenterID, "comment_id", commentID)
	}
}

func (n *NoopNotifier) OnPostLiked(ctx context.Context, postID, likerID uint64) {
	if n.Logger != nil {
		n.Logger.Debug("noop notify: post liked", "post_id", postID, "liker", likerID)
	}
}
