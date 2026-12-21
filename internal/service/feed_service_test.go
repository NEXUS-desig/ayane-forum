package service

import (
	"context"
	"testing"
	"time"

	"forum/internal/model"
	"forum/internal/repository"
)

func newFeedTestService(t *testing.T) (*postService, *gormDBBundle, repository.FollowRepository, repository.CircleRepository) {
	t.Helper()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	favRepo := repository.NewFavoriteRepository(db)
	psvc := NewPostService(db, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, nil).(*postService)
	return psvc, &gormDBBundle{db: db, users: userRepo, posts: postRepo},
		repository.NewFollowRepository(db), repository.NewCircleRepository(db)
}

func TestFeedLatestOrderAndMeta(t *testing.T) {
	ctx := context.Background()
	svc, b, _, _ := newFeedTestService(t)
	u := seedUser(t, b.db, "alice")
	cat := seedCategory(t, b.db)
	cat.Color = "#abc"
	if err := b.db.Model(&model.Category{}).Where("id = ?", cat.ID).Update("color", "#abc").Error; err != nil {
		t.Fatal(err)
	}
	if err := b.db.Model(&model.User{}).Where("id = ?", u.ID).Update("level", 3).Error; err != nil {
		t.Fatal(err)
	}
	t0 := time.Now().Add(-3 * time.Hour)
	old := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "old", Content: "c",
		CreatedAt: t0, LastReplyAt: t0}
	newer := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "newer", Content: "c",
		CreatedAt: t0.Add(2 * time.Hour), LastReplyAt: t0.Add(2 * time.Hour)}
	if err := b.db.Create(old).Error; err != nil {
		t.Fatal(err)
	}
	if err := b.db.Create(newer).Error; err != nil {
		t.Fatal(err)
	}
	list, total, err := svc.ListFeed(ctx, u.ID, "latest", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 2 || list[0].ID != newer.ID {
		t.Fatalf("latest feed total=%d order=%v", total, feedIDs(list))
	}
	if list[0].Author == nil || list[0].Author.Username != "alice" || list[0].Author.Level != 3 {
		t.Fatalf("author not enriched: %+v", list[0].Author)
	}
	if list[0].Circle == nil || list[0].Circle.ID != cat.ID || list[0].Circle.Name != "c" || list[0].Circle.Color != "#abc" {
		t.Fatalf("circle not enriched: %+v", list[0].Circle)
	}
}

func TestFeedHotWindowAndScore(t *testing.T) {
	ctx := context.Background()
	svc, b, _, _ := newFeedTestService(t)
	u := seedUser(t, b.db, "alice")
	cat := seedCategory(t, b.db)
	now := time.Now()
	posts := []*model.Post{
		{CategoryID: cat.ID, UserID: u.ID, Title: "a", Content: "c", LikeCount: 1,
			CreatedAt: now.Add(-time.Hour), LastReplyAt: now.Add(-time.Hour)},
		{CategoryID: cat.ID, UserID: u.ID, Title: "b", Content: "c", LikeCount: 5,
			CreatedAt: now.Add(-2 * time.Hour), LastReplyAt: now.Add(-2 * time.Hour)},
		{CategoryID: cat.ID, UserID: u.ID, Title: "c", Content: "c", ReplyCount: 10,
			CreatedAt: now.Add(-3 * time.Hour), LastReplyAt: now.Add(-3 * time.Hour)},
		// 30 天前以外，即使分数很高也不参与
		{CategoryID: cat.ID, UserID: u.ID, Title: "old", Content: "c", LikeCount: 1000,
			CreatedAt: now.AddDate(0, 0, -31), LastReplyAt: now.AddDate(0, 0, -31)},
	}
	for _, p := range posts {
		if err := b.db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	list, total, err := svc.ListFeed(ctx, u.ID, "hot", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(list) != 3 {
		t.Fatalf("hot total=%d len=%d, want 3", total, len(list))
	}
	// c: 0*3+10*2=20, b: 5*3=15, a: 1*3=3
	if list[0].Title != "c" || list[1].Title != "b" || list[2].Title != "a" {
		t.Fatalf("hot order = %v, want [c b a]", postTitles(list))
	}
}

func TestFeedFollowingUnionAndEmpty(t *testing.T) {
	ctx := context.Background()
	svc, b, followRepo, circleRepo := newFeedTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	u3 := seedUser(t, b.db, "u3")
	catA := &model.Category{Name: "A"}
	catB := &model.Category{Name: "B"}
	catC := &model.Category{Name: "C"}
	for _, c := range []*model.Category{catA, catB, catC} {
		if err := b.db.Create(c).Error; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := followRepo.Follow(ctx, u1.ID, u2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := circleRepo.Join(ctx, nil, catB.ID, u1.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	posts := []*model.Post{
		{CategoryID: catA.ID, UserID: u2.ID, Title: "byU2A", Content: "c",
			CreatedAt: now.Add(-4 * time.Hour), LastReplyAt: now.Add(-4 * time.Hour)},
		{CategoryID: catB.ID, UserID: u3.ID, Title: "byU3B", Content: "c",
			CreatedAt: now.Add(-3 * time.Hour), LastReplyAt: now.Add(-3 * time.Hour)},
		{CategoryID: catB.ID, UserID: u2.ID, Title: "byU2B", Content: "c",
			CreatedAt: now.Add(-2 * time.Hour), LastReplyAt: now.Add(-2 * time.Hour)},
		{CategoryID: catC.ID, UserID: u3.ID, Title: "byU3C", Content: "c",
			CreatedAt: now.Add(-time.Hour), LastReplyAt: now.Add(-time.Hour)},
		{CategoryID: catA.ID, UserID: u1.ID, Title: "bySelf", Content: "c",
			CreatedAt: now.Add(-30 * time.Minute), LastReplyAt: now.Add(-30 * time.Minute)},
	}
	for _, p := range posts {
		if err := b.db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	list, total, err := svc.ListFeed(ctx, u1.ID, "following", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(list) != 3 {
		t.Fatalf("following total=%d len=%d, want 3", total, len(list))
	}
	// 去重 + created_at desc：byU2B, byU3B, byU2A
	if list[0].Title != "byU2B" || list[1].Title != "byU3B" || list[2].Title != "byU2A" {
		t.Fatalf("following order = %v", postTitles(list))
	}

	// 无关注无圈子：空列表
	list, total, err = svc.ListFeed(ctx, u3.ID, "following", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(list) != 0 || list == nil {
		t.Fatalf("empty following = %v/%d, want empty slice", list, total)
	}
}

func TestFeedInvalidScope(t *testing.T) {
	ctx := context.Background()
	svc, b, _, _ := newFeedTestService(t)
	u := seedUser(t, b.db, "u1")
	if _, _, err := svc.ListFeed(ctx, u.ID, "unknown", 1, 10); appErrOf(t, err).HTTP != 400 {
		t.Fatalf("invalid scope should be 400: %v", err)
	}
}

func postTitles(list []*model.Post) []string {
	out := make([]string, 0, len(list))
	for _, p := range list {
		out = append(out, p.Title)
	}
	return out
}

func feedIDs(list []*model.Post) []uint64 {
	out := make([]uint64, 0, len(list))
	for _, p := range list {
		out = append(out, p.ID)
	}
	return out
}
