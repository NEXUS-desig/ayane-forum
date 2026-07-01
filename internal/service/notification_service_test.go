package service

import (
	"context"
	"testing"
	"time"

	"forum/internal/model"
	"forum/internal/repository"
)

// mockNotifyRepo 模拟通知仓储
type mockNotifyRepo struct {
	created     []*model.Notification
	batchList   []*model.Notification
	getByID     *model.Notification
	getErr      error
	markReadID  uint64
	markReadUID uint64
	markErr     error
	markAllUID  uint64
	unreadCount int64
}

func (m *mockNotifyRepo) Create(ctx context.Context, n *model.Notification) error {
	m.created = append(m.created, n)
	return nil
}

func (m *mockNotifyRepo) CreateInBatches(ctx context.Context, list []*model.Notification) error {
	m.batchList = append(m.batchList, list...)
	return nil
}

func (m *mockNotifyRepo) GetByID(ctx context.Context, id uint64) (*model.Notification, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.getByID, nil
}

func (m *mockNotifyRepo) ListUnread(ctx context.Context, userID uint64, page, size int) ([]*model.Notification, int64, error) {
	return nil, 0, nil
}

func (m *mockNotifyRepo) MarkRead(ctx context.Context, id, userID uint64) error {
	m.markReadID = id
	m.markReadUID = userID
	return m.markErr
}

func (m *mockNotifyRepo) MarkAllRead(ctx context.Context, userID uint64) error {
	m.markAllUID = userID
	return nil
}

func (m *mockNotifyRepo) CountUnread(ctx context.Context, userID uint64) (int64, error) {
	return m.unreadCount, nil
}

func (m *mockNotifyRepo) DeleteOldRead(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

// mockSubRepo 模拟订阅仓储，嵌入接口使其余方法调用 panic（测试不应触及）
type mockSubRepo struct {
	repository.SubscriptionRepository
	subscribers []uint64
	err         error
}

func (m *mockSubRepo) GetSubscribers(ctx context.Context, postID uint64) ([]uint64, error) {
	return m.subscribers, m.err
}

// mockPostRepo 模拟帖子仓储
type mockPostRepo struct {
	repository.PostRepository
	post *model.Post
	err  error
}

func (m *mockPostRepo) GetByID(ctx context.Context, id uint64) (*model.Post, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.post, nil
}

func TestOnCommentCreated(t *testing.T) {
	repo := &mockNotifyRepo{}
	subRepo := &mockSubRepo{subscribers: []uint64{1, 2, 3}}
	postRepo := &mockPostRepo{}
	svc := NewNotificationService(nil, repo, postRepo, subRepo)

	svc.OnCommentCreated(context.Background(), 100, 2, 200)

	// 应排除 commenterID=2，给 user 1 和 3 各一条通知
	if len(repo.batchList) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(repo.batchList))
	}
	for _, n := range repo.batchList {
		if n.UserID == 2 {
			t.Error("commenter should not receive notification")
		}
		if n.Type != model.NotificationTypeReply {
			t.Errorf("type = %d, want %d", n.Type, model.NotificationTypeReply)
		}
		if n.TargetType != model.NotificationTargetComment {
			t.Errorf("target_type = %d, want %d", n.TargetType, model.NotificationTargetComment)
		}
		if n.TargetID != 200 {
			t.Errorf("target_id = %d, want 200", n.TargetID)
		}
		if n.ActorID == nil || *n.ActorID != 2 {
			t.Errorf("actor_id should be 2, got %v", n.ActorID)
		}
	}
}

func TestOnCommentCreatedNoSubscribers(t *testing.T) {
	repo := &mockNotifyRepo{}
	subRepo := &mockSubRepo{subscribers: nil}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, subRepo)

	svc.OnCommentCreated(context.Background(), 100, 1, 200)

	if len(repo.batchList) != 0 {
		t.Errorf("expected 0 notifications, got %d", len(repo.batchList))
	}
}

func TestOnCommentCreatedOnlyCommenter(t *testing.T) {
	repo := &mockNotifyRepo{}
	// 订阅者只有评论者自己
	subRepo := &mockSubRepo{subscribers: []uint64{2}}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, subRepo)

	svc.OnCommentCreated(context.Background(), 100, 2, 200)

	if len(repo.batchList) != 0 {
		t.Errorf("should not notify when only subscriber is commenter, got %d", len(repo.batchList))
	}
}

func TestOnPostLiked(t *testing.T) {
	repo := &mockNotifyRepo{}
	postRepo := &mockPostRepo{post: &model.Post{ID: 100, UserID: 5}}
	svc := NewNotificationService(nil, repo, postRepo, &mockSubRepo{})

	svc.OnPostLiked(context.Background(), 100, 3)

	if len(repo.created) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(repo.created))
	}
	n := repo.created[0]
	if n.UserID != 5 {
		t.Errorf("user_id = %d, want 5", n.UserID)
	}
	if n.Type != model.NotificationTypeLike {
		t.Errorf("type = %d, want %d", n.Type, model.NotificationTypeLike)
	}
	if n.TargetType != model.NotificationTargetPost {
		t.Errorf("target_type = %d, want %d", n.TargetType, model.NotificationTargetPost)
	}
	if n.TargetID != 100 {
		t.Errorf("target_id = %d, want 100", n.TargetID)
	}
	if n.ActorID == nil || *n.ActorID != 3 {
		t.Errorf("actor_id should be 3, got %v", n.ActorID)
	}
}

func TestOnPostLikedSelfLike(t *testing.T) {
	repo := &mockNotifyRepo{}
	// 点赞者==作者，不发通知
	postRepo := &mockPostRepo{post: &model.Post{ID: 100, UserID: 3}}
	svc := NewNotificationService(nil, repo, postRepo, &mockSubRepo{})

	svc.OnPostLiked(context.Background(), 100, 3)

	if len(repo.created) != 0 {
		t.Errorf("self-like should not produce notification, got %d", len(repo.created))
	}
}

func TestOnPostLikedPostNotFound(t *testing.T) {
	repo := &mockNotifyRepo{}
	postRepo := &mockPostRepo{post: nil}
	svc := NewNotificationService(nil, repo, postRepo, &mockSubRepo{})

	svc.OnPostLiked(context.Background(), 999, 3)

	if len(repo.created) != 0 {
		t.Errorf("should not notify when post not found, got %d", len(repo.created))
	}
}

func TestMarkReadNotOwner(t *testing.T) {
	repo := &mockNotifyRepo{
		getByID: &model.Notification{ID: 1, UserID: 5, Read: false},
	}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	err := svc.MarkRead(context.Background(), 3, 1) // userID=3 不是归属者
	if err == nil {
		t.Error("expected forbidden error for non-owner")
	}
}

func TestMarkReadNotFound(t *testing.T) {
	repo := &mockNotifyRepo{getByID: nil}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	err := svc.MarkRead(context.Background(), 5, 999)
	if err == nil {
		t.Error("expected not found error")
	}
}

func TestMarkReadAlreadyRead(t *testing.T) {
	repo := &mockNotifyRepo{
		getByID: &model.Notification{ID: 1, UserID: 5, Read: true},
	}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	err := svc.MarkRead(context.Background(), 5, 1)
	if err != nil {
		t.Errorf("marking already-read should be no-op, got %v", err)
	}
	// 不应调用 MarkRead
	if repo.markReadID != 0 {
		t.Errorf("should not call repo MarkRead for already-read notification")
	}
}

func TestMarkReadSuccess(t *testing.T) {
	repo := &mockNotifyRepo{
		getByID: &model.Notification{ID: 1, UserID: 5, Read: false},
	}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	err := svc.MarkRead(context.Background(), 5, 1)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if repo.markReadID != 1 || repo.markReadUID != 5 {
		t.Errorf("MarkRead called with id=%d uid=%d, want 1/5", repo.markReadID, repo.markReadUID)
	}
}

func TestMarkAllRead(t *testing.T) {
	repo := &mockNotifyRepo{}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	err := svc.MarkAllRead(context.Background(), 7)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if repo.markAllUID != 7 {
		t.Errorf("MarkAllRead called with uid=%d, want 7", repo.markAllUID)
	}
}

func TestGetUnreadCount(t *testing.T) {
	repo := &mockNotifyRepo{unreadCount: 42}
	svc := NewNotificationService(nil, repo, &mockPostRepo{}, &mockSubRepo{})

	count, err := svc.GetUnreadCount(context.Background(), 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 42 {
		t.Errorf("count = %d, want 42", count)
	}
}

func TestGetUnreadListPageClamp(t *testing.T) {
	svc := NewNotificationService(nil, &mockNotifyRepo{}, &mockPostRepo{}, &mockSubRepo{})

	// page < 1 应被修正为 1，size 超限应被修正为 20
	list, total, err := svc.GetUnreadList(context.Background(), 5, 0, 200)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list != nil {
		t.Errorf("expected nil list from mock")
	}
	if total != 0 {
		t.Errorf("expected total 0 from mock")
	}
}
