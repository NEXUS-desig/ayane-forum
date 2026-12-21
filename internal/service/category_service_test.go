package service

import (
	"context"
	"testing"

	"forum/internal/model"
	"forum/internal/repository"
)

func TestCategoryDeleteRejectsNonEmptyCategory(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	catRepo := repository.NewCategoryRepository(db)
	svc := NewCategoryService(db, catRepo)
	u := seedUser(t, db, "u1")
	cat := seedCategory(t, db)

	p := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "t", Content: "c"}
	if err := db.Create(p).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, cat.ID); appErrCode(err) != 40901 {
		t.Fatalf("delete non-empty category err = %v (code %d), want 40901", err, appErrCode(err))
	}
	// 软删除帖子后（版块内无有效帖子）允许删除
	if err := db.Delete(&model.Post{}, p.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, cat.ID); err != nil {
		t.Fatalf("delete empty category: %v", err)
	}
	got, err := catRepo.GetByID(ctx, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("category should be deleted")
	}
}
