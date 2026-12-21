package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"forum/internal/repository"
)

func newConversationTestService(t *testing.T) (*conversationService, repository.OnlineRepository, *gormDBBundle) {
	db := newTestDB(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	convRepo := repository.NewConversationRepository(db)
	onlineRepo := repository.NewOnlineRepository(rdb)
	userRepo := repository.NewUserRepository(db)
	svc := NewConversationService(db, convRepo, onlineRepo, userRepo).(*conversationService)
	return svc, onlineRepo, &gormDBBundle{db: db, users: userRepo}
}

func TestGetOrCreateConversationIdempotent(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newConversationTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")

	c1, err := svc.GetOrCreateConversation(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := svc.GetOrCreateConversation(ctx, u2.ID, u1.ID) // 反向入参也应命中同一会话
	if err != nil {
		t.Fatal(err)
	}
	if c1.ID != c2.ID {
		t.Fatalf("conversation ids differ: %d vs %d", c1.ID, c2.ID)
	}
	if _, err := svc.GetOrCreateConversation(ctx, u1.ID, u1.ID); err == nil {
		t.Fatal("self conversation should be rejected")
	}
	if _, err := svc.GetOrCreateConversation(ctx, u1.ID, 9999); err == nil {
		t.Fatal("conversation with missing user should be rejected")
	}
}

func TestConversationSendAndRead(t *testing.T) {
	ctx := context.Background()
	svc, onlineRepo, b := newConversationTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	conv, err := svc.GetOrCreateConversation(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendMessage(ctx, u1.ID, conv.ID, "hello"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendMessage(ctx, u1.ID, conv.ID, "world"); err != nil {
		t.Fatal(err)
	}
	unread, err := onlineRepo.GetUnread(ctx, u2.ID, conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unread != 2 {
		t.Fatalf("unread = %d, want 2", unread)
	}
	// 非成员不能读
	if _, _, err := svc.ListMessages(ctx, 9999, conv.ID, 1, 50); err == nil {
		t.Fatal("non-member should be forbidden")
	}
	list, total, err := svc.ListMessages(ctx, u2.ID, conv.ID, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(list) != 2 || list[0].Content != "hello" || list[1].Content != "world" {
		t.Fatalf("messages = %+v total=%d", list, total)
	}
	unread, _ = onlineRepo.GetUnread(ctx, u2.ID, conv.ID)
	if unread != 0 {
		t.Fatalf("unread after read = %d, want 0", unread)
	}
	// 超长消息
	if _, err := svc.SendMessage(ctx, u1.ID, conv.ID, string(make([]rune, maxMessageRunes+1))); err == nil {
		t.Fatal("oversized message should be rejected")
	}
}

func TestConversationRecallTwiceAndMaskLastMessage(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newConversationTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	conv, err := svc.GetOrCreateConversation(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := svc.SendMessage(ctx, u1.ID, conv.ID, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RecallMessage(ctx, u1.ID, msg.ID); err != nil {
		t.Fatalf("first recall: %v", err)
	}
	if err := svc.RecallMessage(ctx, u1.ID, msg.ID); err == nil {
		t.Fatal("second recall should fail")
	}
	// 会话列表不能泄露撤回消息原文
	list, _, err := svc.ListConversations(ctx, u2.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("conversations = %d", len(list))
	}
	if list[0].LastMessage != "" {
		t.Fatalf("recalled last message leaked content %q", list[0].LastMessage)
	}
	// 消息列表中撤回内容同样被清空
	msgs, _, err := svc.ListMessages(ctx, u2.ID, conv.ID, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Content != "" || msgs[0].RecalledAt == nil {
		t.Fatalf("recalled message = %+v", msgs[0])
	}
}

func TestCountUnreadByUserOnlyOwnConversations(t *testing.T) {
	ctx := context.Background()
	svc, _, b := newConversationTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	u3 := seedUser(t, b.db, "u3")
	conv12, err := svc.GetOrCreateConversation(ctx, u1.ID, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	conv23, err := svc.GetOrCreateConversation(ctx, u2.ID, u3.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendMessage(ctx, u1.ID, conv12.ID, "hi u2"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendMessage(ctx, u3.ID, conv23.ID, "hi u2"); err != nil {
		t.Fatal(err)
	}
	convRepo := repository.NewConversationRepository(b.db)
	got, err := convRepo.CountUnreadByUser(ctx, u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got[conv12.ID] != 1 || got[conv23.ID] != 1 {
		t.Fatalf("unread = %v, want one message in each of %d/%d", got, conv12.ID, conv23.ID)
	}
	if len(got) != 2 {
		t.Fatalf("unread map size = %d, want 2", len(got))
	}
}
