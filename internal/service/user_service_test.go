package service

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
)

func newUserTestService(t *testing.T) (*userService, *redis.Client, *gormDBBundle) {
	db := newTestDB(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	userRepo := repository.NewUserRepository(db)
	svc := NewUserService(db, userRepo, rdb).(*userService)
	return svc, rdb, &gormDBBundle{db: db, users: userRepo}
}

func TestChangePasswordValidatesAndBumpsTokenVersion(t *testing.T) {
	ctx := context.Background()
	svc, rdb, b := newUserTestService(t)
	hash, _ := auth.HashPassword("oldpass1")
	u := &model.User{Username: "u1", PasswordHash: hash, Nickname: "u1", AvatarColor: "#123456"}
	if err := b.db.Create(u).Error; err != nil {
		t.Fatal(err)
	}

	if err := svc.ChangePassword(ctx, u.ID, "wrong", "newpass1"); appErrCode(err) != 40102 {
		t.Fatalf("wrong old password err = %v, want 40102", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "oldpass1", "123"); appErrCode(err) != 40001 {
		t.Fatalf("short password err = %v, want 40001", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "oldpass1", strings.Repeat("a", 73)); appErrCode(err) != 40001 {
		t.Fatalf("too-long password err = %v, want 40001", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "oldpass1", "newpass1"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	got, err := b.users.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.VerifyPassword(got.PasswordHash, "newpass1") {
		t.Fatal("new password not persisted")
	}
	ver, err := rdb.Get(ctx, "token_ver:"+strconv.FormatUint(u.ID, 10)).Int64()
	if err != nil {
		t.Fatalf("token version not bumped: %v", err)
	}
	if ver != 1 {
		t.Fatalf("token version = %d, want 1", ver)
	}
}

func TestUpdateProfileValidation(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newUserTestService(t)
	u := seedUser(t, b.db, "u1")

	bad := "red"
	if err := svc.UpdateProfile(ctx, u.ID, "nick", &bad, nil); err == nil {
		t.Fatal("invalid avatar color should be rejected")
	}
	// 前端保存资料时可能传空字符串，应视为“不修改”而不是报错
	empty := ""
	if err := svc.UpdateProfile(ctx, u.ID, "nick", &empty, nil); err != nil {
		t.Fatalf("empty avatar color should be treated as no-op: %v", err)
	}
	short := "#abc"
	if err := svc.UpdateProfile(ctx, u.ID, "nick", &short, nil); err != nil {
		t.Fatalf("3-digit hex color should be accepted: %v", err)
	}
	ok := "#AABBCC"
	sig := "hello"
	if err := svc.UpdateProfile(ctx, u.ID, "  nick  ", &ok, &sig); err != nil {
		t.Fatalf("valid profile: %v", err)
	}
	got, _ := b.users.GetByID(ctx, u.ID)
	if got.Nickname != "nick" || got.AvatarColor != "#AABBCC" || got.Signature != "hello" {
		t.Fatalf("profile = %+v", got)
	}
	if err := svc.UpdateProfile(ctx, u.ID, "   ", nil, nil); err == nil {
		t.Fatal("blank nickname should be rejected")
	}
}

func TestUpdateRolePermission(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newUserTestService(t)
	admin := seedUser(t, b.db, "admin")
	user := seedUser(t, b.db, "user")
	if err := b.db.Model(&model.User{}).Where("id = ?", admin.ID).Update("role", model.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
	// 普通用户不能改角色
	if err := svc.UpdateRole(ctx, user.ID, admin.ID, model.RoleUser); err == nil {
		t.Fatal("normal user must not change roles")
	}
	// 管理员不能改自己
	if err := svc.UpdateRole(ctx, admin.ID, admin.ID, model.RoleUser); err == nil {
		t.Fatal("admin must not change own role")
	}
	// 管理员可提升他人
	if err := svc.UpdateRole(ctx, admin.ID, user.ID, model.RoleMod); err != nil {
		t.Fatalf("promote: %v", err)
	}
	got, _ := b.users.GetByID(ctx, user.ID)
	if got.Role != model.RoleMod {
		t.Fatalf("role = %d, want mod", got.Role)
	}
}
