package service

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
)

func reloadUser(t *testing.T, db *gorm.DB, id uint64) *model.User {
	t.Helper()
	var u model.User
	if err := db.First(&u, id).Error; err != nil {
		t.Fatalf("reload user: %v", err)
	}
	return &u
}

func TestLevelRules(t *testing.T) {
	cases := []struct {
		exp   int
		level int
		next  int
		prog  float64
	}{
		{-5, 1, 100, 0},
		{0, 1, 100, 0},
		{50, 1, 100, 0.5},
		{99, 1, 100, 0.99},
		{100, 2, 250, 0},
		{249, 2, 250, (249 - 100) / 150.0},
		{250, 3, 450, 0},
		{450, 4, 700, 0},
		{9199, 14, 9200, (9199 - 7600) / 1600.0},
		{9200, 15, 9200, 1},
		{20000, 15, 20000, 1},
	}
	for _, tc := range cases {
		if got := LevelForExp(tc.exp); got != tc.level {
			t.Fatalf("LevelForExp(%d) = %d, want %d", tc.exp, got, tc.level)
		}
		if got := NextLevelExp(tc.exp); got != tc.next {
			t.Fatalf("NextLevelExp(%d) = %d, want %d", tc.exp, got, tc.next)
		}
		if got := LevelProgress(tc.exp); got < tc.prog-1e-9 || got > tc.prog+1e-9 {
			t.Fatalf("LevelProgress(%d) = %v, want %v", tc.exp, got, tc.prog)
		}
	}
}

func TestExpAwardDedupAndLevelUp(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	expRepo := repository.NewExpRepository(db)
	svc := NewExpService(db, userRepo, expRepo)
	u := seedUser(t, db, "u1")

	if err := svc.Award(ctx, u.ID, 10, model.ExpReasonPostCreate, "1"); err != nil {
		t.Fatal(err)
	}
	// 相同 (user, reason, ref) 不重复加
	if err := svc.Award(ctx, u.ID, 10, model.ExpReasonPostCreate, "1"); err != nil {
		t.Fatal(err)
	}
	got := reloadUser(t, db, u.ID)
	if got.Exp != 10 || got.Level != 1 {
		t.Fatalf("exp/level = %d/%d, want 10/1", got.Exp, got.Level)
	}
	var logs int64
	db.Model(&model.ExpLog{}).Count(&logs)
	if logs != 1 {
		t.Fatalf("exp logs = %d, want 1", logs)
	}

	// 加满 100 后升到 Lv2
	if err := svc.Award(ctx, u.ID, 90, model.ExpReasonCommentCreate, "2"); err != nil {
		t.Fatal(err)
	}
	got = reloadUser(t, db, u.ID)
	if got.Exp != 100 || got.Level != 2 {
		t.Fatalf("exp/level = %d/%d, want 100/2", got.Exp, got.Level)
	}

	// ref_id 为空时自动生成唯一值，可多次入账
	if err := svc.Award(ctx, u.ID, 1, "manual", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.Award(ctx, u.ID, 1, "manual", ""); err != nil {
		t.Fatal(err)
	}
	got = reloadUser(t, db, u.ID)
	if got.Exp != 102 {
		t.Fatalf("exp = %d, want 102", got.Exp)
	}
}

func TestExpIntegrationPostCommentLike(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	favRepo := repository.NewFavoriteRepository(db)
	expRepo := repository.NewExpRepository(db)
	expSvc := NewExpService(db, userRepo, expRepo)

	psvc := NewPostService(db, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, nil).(*postService)
	psvc.SetExpService(expSvc)
	csvc := NewCommentService(db, commentRepo, postRepo, userRepo, subRepo, noopNotifier{}, likeRepo).(*commentService)
	csvc.SetExpService(expSvc)
	isvc := NewInteractionService(db, likeRepo, favRepo, subRepo, postRepo, commentRepo, catRepo, noopNotifier{}, userRepo).(*interactionService)
	isvc.SetExpService(expSvc)

	author := seedUser(t, db, "author")
	fan := seedUser(t, db, "fan")
	cat := seedCategory(t, db)

	post, err := psvc.Create(ctx, author.ID, cat.ID, "title", "content")
	if err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 10 || got.Level != 1 {
		t.Fatalf("author after post = exp %d level %d, want 10/1", got.Exp, got.Level)
	}

	comment, err := csvc.Create(ctx, post.ID, fan.ID, 0, "nice")
	if err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, fan.ID); got.Exp != 3 {
		t.Fatalf("fan after comment exp = %d, want 3", got.Exp)
	}

	// 点赞帖子：作者 +2；取消不扣；重复点赞不再加
	if err := isvc.LikePost(ctx, fan.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 12 {
		t.Fatalf("author after like exp = %d, want 12", got.Exp)
	}
	if err := isvc.UnlikePost(ctx, fan.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 12 {
		t.Fatalf("author after unlike exp = %d, want 12", got.Exp)
	}
	if err := isvc.LikePost(ctx, fan.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 12 {
		t.Fatalf("author after re-like exp = %d, want 12", got.Exp)
	}

	// 评论点赞：评论作者 +1
	if err := isvc.LikeComment(ctx, author.ID, comment.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, fan.ID); got.Exp != 4 {
		t.Fatalf("fan after comment like exp = %d, want 4", got.Exp)
	}
	if err := isvc.LikeComment(ctx, author.ID, comment.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, fan.ID); got.Exp != 4 {
		t.Fatalf("fan after duplicate comment like exp = %d, want 4", got.Exp)
	}

	// 另一位用户点赞：作者再 +2（每位点赞者首次点赞各 +2）
	fan2 := seedUser(t, db, "fan2")
	if err := isvc.LikePost(ctx, fan2.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 14 {
		t.Fatalf("author after second liker exp = %d, want 14", got.Exp)
	}

	// 自赞不加经验
	if err := isvc.LikePost(ctx, author.ID, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloadUser(t, db, author.ID); got.Exp != 14 {
		t.Fatalf("author after self-like exp = %d, want 14", got.Exp)
	}
}
