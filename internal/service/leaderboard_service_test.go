package service

import (
	"context"
	"testing"
	"time"

	"forum/internal/model"
	"forum/internal/repository"
)

func TestLeaderboardPeriods(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	expRepo := repository.NewExpRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	checkinRepo := repository.NewCheckinRepository(db)
	svc := NewLeaderboardService(expRepo, postRepo, commentRepo, checkinRepo, userRepo).(*leaderboardService)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, beijingZone)
	svc.now = func() time.Time { return now }

	u1 := seedUser(t, db, "u1")
	u2 := seedUser(t, db, "u2")
	u3 := seedUser(t, db, "u3")
	cat := seedCategory(t, db)

	expLogs := []*model.ExpLog{
		{UserID: u1.ID, Amount: 10, Reason: model.ExpReasonPostCreate, RefID: "1", CreatedAt: now.Add(-time.Hour)},
		{UserID: u1.ID, Amount: 5, Reason: model.ExpReasonCheckin, RefID: beijingDate(now), CreatedAt: now},
		{UserID: u2.ID, Amount: 8, Reason: model.ExpReasonCommentCreate, RefID: "2", CreatedAt: now.Add(-2 * time.Hour)},
		// 25 天前：落在 month 窗口、不在 week 窗口
		{UserID: u3.ID, Amount: 100, Reason: model.ExpReasonPostCreate, RefID: "3", CreatedAt: now.AddDate(0, 0, -25)},
	}
	for _, l := range expLogs {
		if err := db.Create(l).Error; err != nil {
			t.Fatal(err)
		}
	}

	// 发帖 / 评论时间窗
	posts := []*model.Post{
		{CategoryID: cat.ID, UserID: u1.ID, Title: "recent", Content: "c",
			CreatedAt: now.Add(-time.Hour), LastReplyAt: now.Add(-time.Hour)},
		{CategoryID: cat.ID, UserID: u3.ID, Title: "old", Content: "c",
			CreatedAt: now.AddDate(0, 0, -40), LastReplyAt: now.AddDate(0, 0, -40)},
	}
	for _, p := range posts {
		if err := db.Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	comments := []*model.Comment{
		{PostID: posts[0].ID, UserID: u1.ID, Content: "a", CreatedAt: now.Add(-time.Hour)},
		{PostID: posts[0].ID, UserID: u1.ID, Content: "b", CreatedAt: now.Add(-30 * time.Minute)},
		{PostID: posts[0].ID, UserID: u2.ID, Content: "old", CreatedAt: now.AddDate(0, 0, -40)},
	}
	for _, c := range comments {
		if err := db.Create(c).Error; err != nil {
			t.Fatal(err)
		}
	}

	// 签到：今天、昨天、10 天前
	checkins := []*model.Checkin{
		{UserID: u1.ID, CheckinDate: beijingDate(now)},
		{UserID: u1.ID, CheckinDate: beijingDate(now.AddDate(0, 0, -1))},
		{UserID: u1.ID, CheckinDate: beijingDate(now.AddDate(0, 0, -10))},
	}
	for _, c := range checkins {
		if err := db.Create(c).Error; err != nil {
			t.Fatal(err)
		}
	}

	res, err := svc.Get(ctx, "week", 20)
	if err != nil {
		t.Fatal(err)
	}
	if res.Period != "week" || len(res.Items) != 2 {
		t.Fatalf("week items = %+v", res)
	}
	first := res.Items[0]
	if first.Rank != 1 || first.User.ID != u1.ID || first.Exp != 15 ||
		first.Posts != 1 || first.Comments != 2 || first.CheckinDays != 2 {
		t.Fatalf("week first = %+v", first)
	}
	if res.Items[1].User.ID != u2.ID || res.Items[1].Exp != 8 || res.Items[1].Comments != 0 {
		t.Fatalf("week second = %+v", res.Items[1])
	}

	res, err = svc.Get(ctx, "month", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 3 || res.Items[0].User.ID != u3.ID || res.Items[0].Exp != 100 {
		t.Fatalf("month items = %+v", res.Items)
	}
	if res.Items[0].Posts != 0 || res.Items[0].Comments != 0 {
		t.Fatalf("month old user counts = %+v", res.Items[0])
	}

	res, err = svc.Get(ctx, "all", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 3 || res.Items[0].User.ID != u3.ID {
		t.Fatalf("all items = %+v", res.Items)
	}
	var u1Item *LeaderboardItem
	for i := range res.Items {
		if res.Items[i].User.ID == u1.ID {
			u1Item = &res.Items[i]
		}
	}
	if u1Item == nil || u1Item.Posts != 1 || u1Item.Comments != 2 || u1Item.CheckinDays != 3 {
		t.Fatalf("all u1 item = %+v", u1Item)
	}

	// limit 与非法 period
	res, err = svc.Get(ctx, "week", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].User.ID != u1.ID {
		t.Fatalf("limit items = %+v", res.Items)
	}
	if _, err := svc.Get(ctx, "year", 20); appErrOf(t, err).HTTP != 400 {
		t.Fatalf("invalid period should be 400: %v", err)
	}
}
