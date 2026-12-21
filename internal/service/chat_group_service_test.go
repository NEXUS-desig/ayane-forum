package service

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"forum/internal/repository"
)

func newChatGroupTestService(t *testing.T) (*chatGroupService, repository.OnlineRepository, *gormDBBundle) {
	db := newTestDB(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	groupRepo := repository.NewChatGroupRepository(db)
	onlineRepo := repository.NewOnlineRepository(rdb)
	userRepo := repository.NewUserRepository(db)
	svc := NewChatGroupService(db, groupRepo, onlineRepo, userRepo).(*chatGroupService)
	return svc, onlineRepo, &gormDBBundle{db: db, users: userRepo}
}

func TestGroupAddMemberAndListMembersPermission(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newChatGroupTestService(t)
	owner := seedUser(t, b.db, "owner")
	member := seedUser(t, b.db, "member")
	outsider := seedUser(t, b.db, "outsider")

	g, err := svc.CreateGroup(ctx, owner.ID, "group", "#123456")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AddMember(ctx, owner.ID, g.ID, member.ID); err != nil {
		t.Fatalf("add member: %v", err)
	}
	// 重复添加 → 冲突
	if err := svc.AddMember(ctx, owner.ID, g.ID, member.ID); err == nil {
		t.Fatal("duplicate add should fail")
	}
	// 不存在的用户不能加入
	if err := svc.AddMember(ctx, owner.ID, g.ID, 999999); err == nil {
		t.Fatal("adding missing user should fail")
	}
	got, err := svc.groupRepo.GetGroup(ctx, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MemberCount != 2 {
		t.Fatalf("member_count = %d, want 2", got.MemberCount)
	}
	// 非成员不能查看成员列表
	if _, _, err := svc.ListMembers(ctx, outsider.ID, g.ID, 1, 20); err == nil {
		t.Fatal("outsider should not list members")
	}
	list, total, err := svc.ListMembers(ctx, member.ID, g.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("members = %d/%d, want 2/2", len(list), total)
	}
}

func TestGroupListMessagesPagingDoesNotClearUnreadOnHistory(t *testing.T) {
	ctx := context.Background()
	svc, onlineRepo, b := newChatGroupTestService(t)
	owner := seedUser(t, b.db, "owner")
	member := seedUser(t, b.db, "member")

	g, err := svc.CreateGroup(ctx, owner.ID, "group", "#123456")
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"m1", "m2", "m3"} {
		if _, err := svc.SendMessage(ctx, owner.ID, g.ID, msg); err != nil {
			t.Fatal(err)
		}
	}
	// 入群时未读初始化为当前消息总数 3
	if err := svc.AddMember(ctx, owner.ID, g.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	unread, _ := onlineRepo.GetGroupUnread(ctx, member.ID, g.ID)
	if unread != 3 {
		t.Fatalf("initial group unread = %d, want 3", unread)
	}

	// 翻历史（page=2，每页 1 条）不能清空未读、不能回退已读位置
	msgs, total, err := svc.ListMessages(ctx, member.ID, g.ID, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(msgs) != 1 {
		t.Fatalf("history page = %d/%d", len(msgs), total)
	}
	unread, _ = onlineRepo.GetGroupUnread(ctx, member.ID, g.ID)
	if unread != 3 {
		t.Fatalf("unread after history page = %d, want 3", unread)
	}
	readPos, _ := onlineRepo.GetGroupRead(ctx, member.ID, g.ID)
	if readPos != 0 {
		t.Fatalf("read pos after history page = %d, want 0", readPos)
	}

	// 第一页（最新）才更新已读位置并清空未读
	fresh, _, err := svc.ListMessages(ctx, member.ID, g.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(fresh) != 3 || fresh[len(fresh)-1].Content != "m3" {
		t.Fatalf("latest page = %+v", fresh)
	}
	unread, _ = onlineRepo.GetGroupUnread(ctx, member.ID, g.ID)
	if unread != 0 {
		t.Fatalf("unread after latest page = %d, want 0", unread)
	}
	readPos, _ = onlineRepo.GetGroupRead(ctx, member.ID, g.ID)
	if readPos != fresh[len(fresh)-1].ID {
		t.Fatalf("read pos = %d, want %d", readPos, fresh[len(fresh)-1].ID)
	}
}

func TestGroupRecallTwiceAndLastMessageMasking(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newChatGroupTestService(t)
	owner := seedUser(t, b.db, "owner")
	member := seedUser(t, b.db, "member")
	g, err := svc.CreateGroup(ctx, owner.ID, "group", "#123456")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AddMember(ctx, owner.ID, g.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	msg, err := svc.SendMessage(ctx, owner.ID, g.ID, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RecallMessage(ctx, owner.ID, g.ID, msg.ID); err != nil {
		t.Fatalf("first recall: %v", err)
	}
	if err := svc.RecallMessage(ctx, owner.ID, g.ID, msg.ID); err == nil {
		t.Fatal("second recall should fail")
	}
	groups, _, err := svc.ListMyGroups(ctx, member.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("groups = %d", len(groups))
	}
	if groups[0].LastMessage == nil {
		t.Fatal("last message should be present")
	}
	if groups[0].LastMessage.Content != "" {
		t.Fatalf("recalled group last message leaked %q", groups[0].LastMessage.Content)
	}
	if groups[0].LastMessage.RecalledAt == nil {
		t.Fatal("last message should be marked recalled")
	}
}

func TestGroupKickClearsUnreadAndSendValidation(t *testing.T) {
	ctx := context.Background()
	svc, onlineRepo, b := newChatGroupTestService(t)
	owner := seedUser(t, b.db, "owner")
	member := seedUser(t, b.db, "member")
	g, err := svc.CreateGroup(ctx, owner.ID, "group", "#123456")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AddMember(ctx, owner.ID, g.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendMessage(ctx, owner.ID, g.ID, "hello"); err != nil {
		t.Fatal(err)
	}
	if unread, _ := onlineRepo.GetGroupUnread(ctx, member.ID, g.ID); unread != 1 {
		t.Fatalf("unread = %d, want 1", unread)
	}
	if err := svc.KickMember(ctx, owner.ID, g.ID, member.ID); err != nil {
		t.Fatalf("kick: %v", err)
	}
	if unread, _ := onlineRepo.GetGroupUnread(ctx, member.ID, g.ID); unread != 0 {
		t.Fatalf("unread after kick = %d, want 0", unread)
	}
	// 被踢后不能发消息
	if _, err := svc.SendMessage(ctx, member.ID, g.ID, "still here?"); err == nil {
		t.Fatal("kicked member should not send")
	}
	// 超长消息
	if _, err := svc.SendMessage(ctx, owner.ID, g.ID, strings.Repeat("字", maxMessageRunes+1)); err == nil {
		t.Fatal("oversized group message should be rejected")
	}
}
