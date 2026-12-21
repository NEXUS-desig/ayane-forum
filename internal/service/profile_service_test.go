package service

import (
	"context"
	"testing"
	"time"

	"forum/internal/model"
	"forum/internal/repository"
)

func newProfileTestService(t *testing.T) (ProfileService, FollowService, *gormDBBundle, *postService) {
	t.Helper()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	followRepo := repository.NewFollowRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	favRepo := repository.NewFavoriteRepository(db)
	psvc := NewPostService(db, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, nil).(*postService)
	followSvc := NewFollowService(followRepo, userRepo)
	profileSvc := NewProfileService(userRepo, followRepo, postRepo, commentRepo, psvc)
	return profileSvc, followSvc, &gormDBBundle{db: db, users: userRepo, posts: postRepo}, psvc
}

func TestPublicProfile(t *testing.T) {
	ctx := context.Background()
	svc, followSvc, b, _ := newProfileTestService(t)
	u1 := seedUser(t, b.db, "alice")
	u2 := seedUser(t, b.db, "bob")
	cat := seedCategory(t, b.db)

	now := time.Now()
	p1 := &model.Post{CategoryID: cat.ID, UserID: u1.ID, Title: "p1", Content: "c", LikeCount: 3,
		CreatedAt: now.Add(-2 * time.Hour), LastReplyAt: now.Add(-2 * time.Hour)}
	p2 := &model.Post{CategoryID: cat.ID, UserID: u1.ID, Title: "p2", Content: "c", LikeCount: 1,
		CreatedAt: now.Add(-time.Hour), LastReplyAt: now.Add(-time.Hour)}
	for _, p := range []*model.Post{p1, p2} {
		if err := b.db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	comment := &model.Comment{PostID: p1.ID, UserID: u1.ID, Content: "c", LikeCount: 2}
	if err := b.db.Create(comment).Error; err != nil {
		t.Fatal(err)
	}
	// u2 的帖子不计入 u1 统计
	if err := b.db.Create(&model.Post{CategoryID: cat.ID, UserID: u2.ID, Title: "x", Content: "c"}).Error; err != nil {
		t.Fatal(err)
	}

	profile, err := svc.GetPublic(ctx, u2.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.IsSelf || profile.IsFollowing {
		t.Fatalf("is_self/is_following = %v/%v, want false/false", profile.IsSelf, profile.IsFollowing)
	}
	if profile.User.Email != "" {
		t.Fatalf("public profile leaked email: %q", profile.User.Email)
	}
	if profile.User.Username != "alice" || profile.User.Level != 1 {
		t.Fatalf("user = %+v", profile.User)
	}
	// 等级进度：与 /api/checkin/status 口径一致（exp=0 → 下一级 100，进度 0）
	if profile.User.NextLevelExp == nil || *profile.User.NextLevelExp != 100 {
		t.Fatalf("next_level_exp = %v, want 100", profile.User.NextLevelExp)
	}
	if profile.User.Progress == nil || *profile.User.Progress != 0 {
		t.Fatalf("progress = %v, want 0", profile.User.Progress)
	}
	if profile.Stats.Posts != 2 || profile.Stats.Comments != 1 || profile.Stats.LikesReceived != 6 {
		t.Fatalf("stats = %+v, want posts=2 comments=1 likes=6", profile.Stats)
	}
	if len(profile.RecentPosts) != 2 {
		t.Fatalf("recent posts = %d, want 2", len(profile.RecentPosts))
	}
	if profile.RecentPosts[0].ID != p2.ID || profile.RecentPosts[0].Author == nil ||
		profile.RecentPosts[0].Author.Username != "alice" || profile.RecentPosts[0].Category == nil {
		t.Fatalf("recent post not enriched: %+v", profile.RecentPosts[0])
	}

	// 关注后 is_following=true，粉丝数正确
	if _, err := followSvc.Follow(ctx, u2.ID, u1.ID); err != nil {
		t.Fatal(err)
	}
	profile, err = svc.GetPublic(ctx, u2.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !profile.IsFollowing || profile.User.FollowersCount != 1 || profile.User.FollowingCount != 0 {
		t.Fatalf("after follow = following %v counts %d/%d", profile.IsFollowing, profile.User.FollowersCount, profile.User.FollowingCount)
	}

	// 本人查看 is_self=true
	profile, err = svc.GetPublic(ctx, u1.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !profile.IsSelf || profile.IsFollowing {
		t.Fatalf("self profile = %+v", profile)
	}
	if profile.User.FollowingCount != 0 || profile.User.FollowersCount != 1 {
		t.Fatalf("self counts = %d/%d", profile.User.FollowersCount, profile.User.FollowingCount)
	}

	// 用户帖子分页
	list, total, err := svc.ListPosts(ctx, u1.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 1 {
		t.Fatalf("user posts = %d/%d, want 1/2", len(list), total)
	}

	if _, err := svc.GetPublic(ctx, u2.ID, 9999); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("missing user profile should be 404: %v", err)
	}
	if _, _, err := svc.ListPosts(ctx, 9999, 1, 20); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("missing user posts should be 404: %v", err)
	}
}
