package service

import (
	"context"
	"errors"
	"testing"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

func newFollowTestService(t *testing.T) (FollowService, *gormDBBundle) {
	t.Helper()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	followRepo := repository.NewFollowRepository(db)
	notifyRepo := repository.NewNotificationRepository(db)
	svc := NewFollowService(followRepo, userRepo, notifyRepo)
	return svc, &gormDBBundle{db: db, users: userRepo}
}

func appErrOf(t *testing.T, err error) *apperr.AppError {
	t.Helper()
	var ae *apperr.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("expected AppError, got %v", err)
	}
	return ae
}

func TestFollowIdempotentAndCounts(t *testing.T) {
	ctx := context.Background()
	svc, b := newFollowTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	u3 := seedUser(t, b.db, "u3")

	count, err := svc.Follow(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("followers = %d, want 1", count)
	}
	// 重复关注幂等
	count, err = svc.Follow(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("followers after duplicate = %d, want 1", count)
	}
	var followRows int64
	b.db.Model(&model.Follow{}).Count(&followRows)
	if followRows != 1 {
		t.Fatalf("follow rows = %d, want 1", followRows)
	}
	// 关注通知只发一次
	var notifications int64
	b.db.Model(&model.Notification{}).
		Where("user_id = ? AND type = ?", u2.ID, model.NotificationTypeFollow).Count(&notifications)
	if notifications != 1 {
		t.Fatalf("follow notifications = %d, want 1", notifications)
	}

	if _, err := svc.Follow(ctx, u3.ID, u2.ID); err != nil {
		t.Fatal(err)
	}
	followers, following, err := svc.Counts(ctx, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if followers != 2 || following != 0 {
		t.Fatalf("u2 followers/following = %d/%d, want 2/0", followers, following)
	}

	// 粉丝列表 / 关注列表
	list, total, err := svc.Followers(ctx, u2.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("followers list = %d/%d, want 2/2", len(list), total)
	}
	if list[0].FollowingCount != 1 || list[1].FollowingCount != 1 {
		t.Fatalf("follower following_count should be 1: %+v", list)
	}
	list, total, err = svc.Following(ctx, u1.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != u2.ID {
		t.Fatalf("following list = %+v total=%d", list, total)
	}

	// 取消关注幂等
	count, err = svc.Unfollow(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("followers after unfollow = %d, want 1", count)
	}
	count, err = svc.Unfollow(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("followers after duplicate unfollow = %d, want 1", count)
	}
	ok, err := svc.IsFollowing(ctx, u1.ID, u2.ID)
	if err != nil || ok {
		t.Fatalf("is following = %v err=%v, want false", ok, err)
	}

	// 空关注列表
	list, total, err = svc.Followers(ctx, u1.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(list) != 0 || list == nil {
		t.Fatalf("empty followers = %v/%d, want empty slice", list, total)
	}
}

func TestFollowErrors(t *testing.T) {
	ctx := context.Background()
	svc, b := newFollowTestService(t)
	u1 := seedUser(t, b.db, "u1")

	if _, err := svc.Follow(ctx, u1.ID, u1.ID); appErrOf(t, err).HTTP != 400 {
		t.Fatalf("self follow should be 400: %v", err)
	}
	if _, err := svc.Follow(ctx, u1.ID, 9999); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("missing followee should be 404: %v", err)
	}
	if _, err := svc.Unfollow(ctx, u1.ID, u1.ID); appErrOf(t, err).HTTP != 400 {
		t.Fatalf("self unfollow should be 400: %v", err)
	}
	if _, _, err := svc.Followers(ctx, 9999, 1, 20); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("followers of missing user should be 404: %v", err)
	}
	if _, _, err := svc.Following(ctx, 9999, 1, 20); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("following of missing user should be 404: %v", err)
	}
}
