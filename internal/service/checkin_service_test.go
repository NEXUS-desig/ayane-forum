package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"forum/internal/model"
	"forum/internal/repository"
)

func newCheckinTestService(t *testing.T, now time.Time) (CheckinService, *gormDBBundle, *checkinService) {
	t.Helper()
	db := newTestDB(t)
	userRepo := repository.NewUserRepository(db)
	checkinRepo := repository.NewCheckinRepository(db)
	expRepo := repository.NewExpRepository(db)
	expSvc := NewExpService(db, userRepo, expRepo)
	svc := NewCheckinService(db, userRepo, checkinRepo, expRepo, expSvc).(*checkinService)
	svc.now = func() time.Time { return now }
	b := &gormDBBundle{db: db, users: userRepo, posts: repository.NewPostRepository(db)}
	return svc, b, svc
}

func TestCheckinFirstAndAlready(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 21, 9, 30, 0, 0, beijingZone)
	svc, b, concrete := newCheckinTestService(t, now)
	u := seedUser(t, b.db, "u1")

	res, err := svc.Checkin(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Already || !res.CheckedInToday || res.Streak != 1 || res.GainedExp != 5 {
		t.Fatalf("first checkin = %+v", res)
	}
	if res.Exp != 5 || res.Level != 1 || res.NextLevelExp != 100 || res.Progress != 0.05 {
		t.Fatalf("first checkin exp fields = %+v", res)
	}

	// 同日重复签到：HTTP 层仍是 200，already=true，gained_exp=0
	res, err = svc.Checkin(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Already || !res.CheckedInToday || res.Streak != 1 || res.GainedExp != 0 {
		t.Fatalf("second checkin = %+v", res)
	}
	if res.Exp != 5 {
		t.Fatalf("exp after duplicate = %d, want 5", res.Exp)
	}

	st, err := svc.Status(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.CheckedInToday || st.Streak != 1 || st.TotalDays != 1 || st.TodayExp != 5 {
		t.Fatalf("status = %+v", st)
	}

	// 昨天签过、今天还没签：连续天数仍有效但不显示今日经验
	concrete.now = func() time.Time { return now.AddDate(0, 0, 1) }
	st, err = svc.Status(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.CheckedInToday || st.Streak != 1 || st.TodayExp != 0 {
		t.Fatalf("status next day before checkin = %+v", st)
	}
}

func TestCheckinStreakAndBreak(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 1, 8, 0, 0, 0, beijingZone)
	svc, b, concrete := newCheckinTestService(t, start)
	u := seedUser(t, b.db, "u1")

	wantGains := []int{5, 6, 7, 8, 9, 10, 11, 11}
	for i, want := range wantGains {
		concrete.now = func() time.Time { return start.AddDate(0, 0, i) }
		res, err := svc.Checkin(ctx, u.ID)
		if err != nil {
			t.Fatalf("day %d: %v", i+1, err)
		}
		if res.Streak != i+1 || res.GainedExp != want {
			t.Fatalf("day %d: streak=%d gained=%d, want %d/%d", i+1, res.Streak, res.GainedExp, i+1, want)
		}
	}
	got := reloadUser(t, b.db, u.ID)
	if got.Exp != 67 || got.CheckinStreak != 8 {
		t.Fatalf("after 8 days exp=%d streak=%d, want 67/8", got.Exp, got.CheckinStreak)
	}

	// 中断两天后重新签到：连续天数重置为 1
	concrete.now = func() time.Time { return start.AddDate(0, 0, 10) }
	res, err := svc.Checkin(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Streak != 1 || res.GainedExp != 5 {
		t.Fatalf("after break = %+v", res)
	}
	st, err := svc.Status(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.TotalDays != 9 || st.Streak != 1 || st.TodayExp != 5 {
		t.Fatalf("status after break = %+v", st)
	}
}

func TestCheckinLevelUp(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 21, 9, 30, 0, 0, beijingZone)
	svc, b, _ := newCheckinTestService(t, now)
	u := seedUser(t, b.db, "u1")
	// 距 Lv2 只差 5 点
	if err := b.db.Model(&model.User{}).Where("id = ?", u.ID).
		Updates(map[string]interface{}{"exp": 95, "level": 1}).Error; err != nil {
		t.Fatal(err)
	}

	res, err := svc.Checkin(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Exp != 100 || res.Level != 2 || res.NextLevelExp != 250 || res.Progress != 0 {
		t.Fatalf("level up result = %+v", res)
	}
	st, err := svc.Status(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Level != 2 || st.Exp != 100 || st.NextLevelExp != 250 {
		t.Fatalf("status after level up = %+v", st)
	}
}

func TestCheckinConcurrentOnlyOnce(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 21, 9, 30, 0, 0, beijingZone)
	svc, b, _ := newCheckinTestService(t, now)
	u := seedUser(t, b.db, "u1")

	var wg sync.WaitGroup
	results := make(chan *CheckinResult, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := svc.Checkin(ctx, u.ID)
			if err != nil {
				errs <- err
				return
			}
			results <- res
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent checkin: %v", err)
	}
	success, already := 0, 0
	for res := range results {
		if res.Already {
			already++
		} else {
			success++
		}
	}
	if success != 1 || already != 1 {
		t.Fatalf("success=%d already=%d, want 1/1", success, already)
	}
	var rows int64
	b.db.Model(&model.Checkin{}).Where("user_id = ?", u.ID).Count(&rows)
	if rows != 1 {
		t.Fatalf("checkin rows = %d, want 1", rows)
	}
	got := reloadUser(t, b.db, u.ID)
	if got.Exp != 5 || got.CheckinStreak != 1 {
		t.Fatalf("exp/streak = %d/%d, want 5/1", got.Exp, got.CheckinStreak)
	}
}

func TestCheckinMissingUser(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := newCheckinTestService(t, time.Now())
	if _, err := svc.Checkin(ctx, 9999); err == nil {
		t.Fatal("checkin for missing user should fail")
	}
	if _, err := svc.Status(ctx, 9999); err == nil {
		t.Fatal("status for missing user should fail")
	}
	var logs int64
	// 缺失用户的签到与经验流水都不应落库
	svc2, b, _ := newCheckinTestService(t, time.Now())
	_, _ = svc2.Checkin(ctx, 9999)
	b.db.Model(&model.Checkin{}).Count(&logs)
	if logs != 0 {
		t.Fatalf("checkin rows = %d, want 0", logs)
	}
}
