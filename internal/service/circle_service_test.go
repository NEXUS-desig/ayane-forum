package service

import (
	"context"
	"testing"

	"forum/internal/middleware"
	"forum/internal/repository"
)

func newCircleTestService(t *testing.T) (CategoryService, *gormDBBundle, repository.CircleRepository) {
	t.Helper()
	db := newTestDB(t)
	catRepo := repository.NewCategoryRepository(db)
	circleRepo := repository.NewCircleRepository(db)
	svc := NewCategoryService(db, catRepo, circleRepo)
	return svc, &gormDBBundle{db: db, users: repository.NewUserRepository(db)}, circleRepo
}

func TestCircleJoinLeaveIdempotent(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := newCircleTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	cat := seedCategory(t, b.db)

	// 版块默认字段
	got, err := svc.Get(ctx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemberCount != 0 || got.Joined || got.Color != "" {
		t.Fatalf("new category = %+v", got)
	}

	count, err := svc.Join(ctx, cat.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("member_count after join = %d, want 1", count)
	}
	// 重复加入幂等
	count, err = svc.Join(ctx, cat.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("member_count after duplicate join = %d, want 1", count)
	}

	userCtx := middleware.WithUserID(ctx, u1.ID)
	cat, err = svc.Get(userCtx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !cat.Joined || cat.MemberCount != 1 {
		t.Fatalf("category after join = %+v", cat)
	}
	list, err := svc.List(userCtx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || !list[0].Joined {
		t.Fatalf("category list = %+v", list)
	}

	// 另一个用户加入，成员数累加；u1 仍为已加入
	if _, err := svc.Join(ctx, cat.ID, u2.ID); err != nil {
		t.Fatal(err)
	}
	cat, err = svc.Get(userCtx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cat.MemberCount != 2 || !cat.Joined {
		t.Fatalf("category after second join = %+v", cat)
	}

	// 退出幂等
	count, err = svc.Leave(ctx, cat.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("member_count after leave = %d, want 1", count)
	}
	count, err = svc.Leave(ctx, cat.ID, u1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("member_count after duplicate leave = %d, want 1", count)
	}
	cat, err = svc.Get(userCtx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cat.Joined || cat.MemberCount != 1 {
		t.Fatalf("category after leave = %+v", cat)
	}

	// 未登录（无 context user）joined=false
	cat, err = svc.Get(ctx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cat.Joined {
		t.Fatal("joined should be false without viewer")
	}

	// 版块不存在
	if _, err := svc.Join(ctx, 9999, u1.ID); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("join missing category should be 404: %v", err)
	}
	if _, err := svc.Leave(ctx, 9999, u1.ID); appErrOf(t, err).HTTP != 404 {
		t.Fatalf("leave missing category should be 404: %v", err)
	}
}

func TestCircleMemberCountNotNegative(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := newCircleTestService(t)
	u := seedUser(t, b.db, "u1")
	cat := seedCategory(t, b.db)
	for i := 0; i < 3; i++ {
		if _, err := svc.Leave(ctx, cat.ID, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.Get(ctx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemberCount != 0 {
		t.Fatalf("member_count = %d, want 0", got.MemberCount)
	}
}
