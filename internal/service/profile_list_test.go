package service

import (
	"context"
	"testing"

	"forum/internal/model"
	"forum/internal/repository"
)

// profileStubRepo 仅实现 UpdateProfile 测试所需方法。
type profileStubRepo struct {
	repository.UserRepository
	user      *model.User
	nickname  string
	color     string
	signature string
	calls     int
}

func (r *profileStubRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return r.user, nil
}

func (r *profileStubRepo) UpdateProfile(ctx context.Context, id uint64, nickname, avatarColor, signature string) error {
	r.nickname, r.color, r.signature = nickname, avatarColor, signature
	r.calls++
	return nil
}

func TestUpdateProfilePreservesUnsetFields(t *testing.T) {
	repo := &profileStubRepo{user: &model.User{ID: 7, Nickname: "old", AvatarColor: "#123456", Signature: "old sig"}}
	svc := NewUserService(nil, repo)

	sig := "new sig"
	if err := svc.UpdateProfile(context.Background(), 7, "newname", nil, &sig); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.nickname != "newname" || repo.color != "#123456" || repo.signature != "new sig" {
		t.Fatalf("unexpected update: nickname=%q color=%q signature=%q", repo.nickname, repo.color, repo.signature)
	}
}

func TestUpdateProfileRejectsEmptyNickname(t *testing.T) {
	repo := &profileStubRepo{user: &model.User{ID: 7}}
	svc := NewUserService(nil, repo)
	if err := svc.UpdateProfile(context.Background(), 7, "  ", nil, nil); err == nil {
		t.Fatal("expected error for blank nickname")
	}
	if repo.calls != 0 {
		t.Fatalf("repo should not be called, calls=%d", repo.calls)
	}
}

// latestStubRepo 用于验证 ListLatest 透传分页与结果。
type latestStubRepo struct {
	repository.PostRepository
	list  []*model.Post
	total int64
	page  int
	size  int
}

func (r *latestStubRepo) ListLatest(ctx context.Context, page, size int) ([]*model.Post, int64, error) {
	r.page, r.size = page, size
	return r.list, r.total, nil
}

func TestListLatestNormalizesPaging(t *testing.T) {
	repo := &latestStubRepo{list: []*model.Post{{ID: 1, Title: "hello"}}, total: 1}
	svc := NewPostService(nil, repo, nil, nil, nil, nil, nil, nil)

	list, total, err := svc.ListLatest(context.Background(), 0, 999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.page != 1 || repo.size != 20 {
		t.Fatalf("expected page=1 size=20, got page=%d size=%d", repo.page, repo.size)
	}
	if len(list) != 1 || total != 1 || list[0].Title != "hello" {
		t.Fatalf("unexpected result: list=%v total=%d", list, total)
	}
}
