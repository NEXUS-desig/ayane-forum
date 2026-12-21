package service

import (
	"context"
	"testing"

	"forum/internal/model"
	"forum/internal/repository"
)

func newInteractionTestService(t *testing.T) (*interactionService, *postService, *gormDBBundle) {
	db := newTestDB(t)
	likeRepo := repository.NewLikeRepository(db)
	favRepo := repository.NewFavoriteRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	userRepo := repository.NewUserRepository(db)
	svc := NewInteractionService(db, likeRepo, favRepo, subRepo, postRepo, commentRepo, catRepo, noopNotifier{}, userRepo).(*interactionService)
	psvc := NewPostService(db, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, nil).(*postService)
	return svc, psvc, &gormDBBundle{db: db, posts: postRepo, users: userRepo}
}

func TestFavoriteAndSubscriptionTotalsExcludeDeletedPosts(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newInteractionTestService(t)
	u := seedUser(t, b.db, "u1")
	cat := seedCategory(t, b.db)
	p1 := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "p1", Content: "c"}
	p2 := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "p2", Content: "c"}
	if err := b.db.Create(p1).Error; err != nil {
		t.Fatal(err)
	}
	if err := b.db.Create(p2).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.FavoritePost(ctx, u.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.FavoritePost(ctx, u.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SubscribePost(ctx, u.ID, p1.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SubscribePost(ctx, u.ID, p2.ID); err != nil {
		t.Fatal(err)
	}
	// 软删除 p2
	if err := b.db.Delete(&model.Post{}, p2.ID).Error; err != nil {
		t.Fatal(err)
	}

	loggedIn := []struct {
		name string
		fn   func() ([]*model.Post, int64, error)
	}{
		{"favorites", func() ([]*model.Post, int64, error) { return svc.ListFavorites(ctx, u.ID, 1, 20) }},
		{"subscriptions", func() ([]*model.Post, int64, error) { return svc.ListSubscribedPosts(ctx, u.ID, 1, 20) }},
	}
	for _, tc := range loggedIn {
		list, total, err := tc.fn()
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(list) != 1 || total != 1 {
			t.Fatalf("%s: len=%d total=%d, want 1/1 (deleted post excluded from both)", tc.name, len(list), total)
		}
		if list[0].ID != p1.ID {
			t.Fatalf("%s: got post %d, want %d", tc.name, list[0].ID, p1.ID)
		}
		if list[0].Author == nil || list[0].Category == nil {
			t.Fatalf("%s: author/category meta not attached: %+v", tc.name, list[0])
		}
	}
}

func TestLikePostIdempotentAndCounts(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newInteractionTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	cat := seedCategory(t, b.db)
	p := &model.Post{CategoryID: cat.ID, UserID: u1.ID, Title: "t", Content: "c"}
	if err := b.db.Create(p).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := svc.LikePost(ctx, u2.ID, p.ID); err != nil {
			t.Fatalf("like %d: %v", i, err)
		}
	}
	got, _ := b.posts.GetByID(ctx, p.ID)
	if got.LikeCount != 1 {
		t.Fatalf("like_count = %d, want 1 (idempotent)", got.LikeCount)
	}
	for i := 0; i < 2; i++ {
		if err := svc.UnlikePost(ctx, u2.ID, p.ID); err != nil {
			t.Fatalf("unlike %d: %v", i, err)
		}
	}
	got, _ = b.posts.GetByID(ctx, p.ID)
	if got.LikeCount != 0 {
		t.Fatalf("like_count = %d, want 0", got.LikeCount)
	}
	// 数据漂移时取消点赞也不应出现负数
	if err := b.db.Model(&model.Post{}).Where("id = ?", p.ID).Update("like_count", 0).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.UnlikePost(ctx, u2.ID, p.ID); err != nil {
		t.Fatalf("unlike on drift: %v", err)
	}
	got, _ = b.posts.GetByID(ctx, p.ID)
	if got.LikeCount < 0 {
		t.Fatalf("like_count = %d, must not be negative", got.LikeCount)
	}
}

func TestUpdateStatusMissingPost(t *testing.T) {
	ctx := context.Background()
	_, psvc, b := newInteractionTestService(t)
	admin := seedUser(t, b.db, "admin")
	if err := b.db.Model(&model.User{}).Where("id = ?", admin.ID).Update("role", model.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
	err := psvc.UpdateStatus(ctx, admin.ID, 99999, model.PostStatusEssence)
	if err == nil {
		t.Fatal("UpdateStatus on missing post should fail")
	}
	// 幂等：重复设置同一状态（MySQL affected rows=0）也应成功
	cat := seedCategory(t, b.db)
	p := &model.Post{CategoryID: cat.ID, UserID: admin.ID, Title: "t", Content: "c", Status: model.PostStatusEssence}
	if err := b.db.Create(p).Error; err != nil {
		t.Fatal(err)
	}
	if err := psvc.UpdateStatus(ctx, admin.ID, p.ID, model.PostStatusEssence); err != nil {
		t.Fatalf("idempotent UpdateStatus: %v", err)
	}
}
