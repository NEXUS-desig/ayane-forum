package service

import (
	"context"
	"strings"
	"testing"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
)

type noopNotifier struct{}

func (noopNotifier) OnCommentCreated(ctx context.Context, postID, commenterID, commentID uint64) {}
func (noopNotifier) OnPostLiked(ctx context.Context, postID, likerID uint64)                     {}

func newCommentTestService(t *testing.T) (*commentService, *gormDBBundle) {
	db := newTestDB(t)
	commentRepo := repository.NewCommentRepository(db)
	postRepo := repository.NewPostRepository(db)
	userRepo := repository.NewUserRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	svc := NewCommentService(db, commentRepo, postRepo, userRepo, subRepo, noopNotifier{}, likeRepo).(*commentService)
	bundle := &gormDBBundle{db: db, comments: commentRepo, posts: postRepo, users: userRepo}
	return svc, bundle
}

type gormDBBundle struct {
	db       *gorm.DB
	comments repository.CommentRepository
	posts    repository.PostRepository
	users    repository.UserRepository
}

func TestCommentFloorNotReusedAfterDelete(t *testing.T) {
	ctx := context.Background()
	svc, b := newCommentTestService(t)
	u := seedUser(t, b.db, "u1")
	cat := seedCategory(t, b.db)
	post := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "t", Content: "c"}
	if err := b.db.Create(post).Error; err != nil {
		t.Fatal(err)
	}

	c1, err := svc.Create(ctx, post.ID, u.ID, 0, "one")
	if err != nil {
		t.Fatal(err)
	}
	c2, err := svc.Create(ctx, post.ID, u.ID, 0, "two")
	if err != nil {
		t.Fatal(err)
	}
	c3, err := svc.Create(ctx, post.ID, u.ID, 0, "three")
	if err != nil {
		t.Fatal(err)
	}
	if c1.Floor != 1 || c2.Floor != 2 || c3.Floor != 3 {
		t.Fatalf("floors = %d,%d,%d", c1.Floor, c2.Floor, c3.Floor)
	}
	if err := svc.Delete(ctx, u.ID, c2.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	c4, err := svc.Create(ctx, post.ID, u.ID, 0, "four")
	if err != nil {
		t.Fatal(err)
	}
	if c4.Floor != 4 {
		t.Fatalf("floor after delete = %d, want 4 (must not reuse deleted floor 2/3)", c4.Floor)
	}
	// 帖子 reply_count 应同步：3 条 - 1 条 + 1 条 = 3
	p, err := b.posts.GetByID(ctx, post.ID)
	if err != nil || p == nil {
		t.Fatalf("get post: %v", err)
	}
	if p.ReplyCount != 3 {
		t.Fatalf("reply_count = %d, want 3", p.ReplyCount)
	}
}

func TestDeleteMainCommentCascadesRepliesAndCounts(t *testing.T) {
	ctx := context.Background()
	svc, b := newCommentTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	cat := seedCategory(t, b.db)
	post := &model.Post{CategoryID: cat.ID, UserID: u1.ID, Title: "t", Content: "c"}
	if err := b.db.Create(post).Error; err != nil {
		t.Fatal(err)
	}
	main, err := svc.Create(ctx, post.ID, u1.ID, 0, "main")
	if err != nil {
		t.Fatal(err)
	}
	r1, err := svc.Create(ctx, post.ID, u2.ID, main.ID, "reply1")
	if err != nil {
		t.Fatal(err)
	}
	r2, err := svc.Create(ctx, post.ID, u2.ID, r1.ID, "reply2") // 回复“回复” → 归并到主楼层
	if err != nil {
		t.Fatal(err)
	}
	if r2.ParentID == nil || *r2.ParentID != main.ID {
		t.Fatalf("reply-to-reply parent = %v, want root %d", r2.ParentID, main.ID)
	}
	if err := svc.Delete(ctx, u1.ID, main.ID); err != nil {
		t.Fatalf("delete main: %v", err)
	}
	p, _ := b.posts.GetByID(ctx, post.ID)
	if p.ReplyCount != 0 {
		t.Fatalf("reply_count = %d, want 0", p.ReplyCount)
	}
	list, total, err := svc.ListByPost(ctx, post.ID, u1.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(list) != 0 {
		t.Fatalf("main comments = %d/%d, want 0", len(list), total)
	}
	// 被删除主楼层的回复也不可再访问
	if _, _, err := svc.ListReplies(ctx, r1.ID, u1.ID, 1, 20); err == nil {
		t.Fatal("replies of deleted comment should return NotFound")
	}
}

func TestCommentCreateValidation(t *testing.T) {
	ctx := context.Background()
	svc, b := newCommentTestService(t)
	u := seedUser(t, b.db, "u1")
	cat := seedCategory(t, b.db)
	post := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "t", Content: "c"}
	if err := b.db.Create(post).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, post.ID, u.ID, 0, strings.Repeat("字", 5001)); err == nil {
		t.Fatal("oversized comment should be rejected")
	}
	// 父评论属于其他帖子
	other := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "t2", Content: "c2"}
	if err := b.db.Create(other).Error; err != nil {
		t.Fatal(err)
	}
	pc, err := svc.Create(ctx, other.ID, u.ID, 0, "other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, post.ID, u.ID, pc.ID, "cross-post reply"); err == nil {
		t.Fatal("reply to comment of another post should be rejected")
	}
	// 锁定帖子
	if err := b.db.Model(&model.Post{}).Where("id = ?", post.ID).Update("status", model.PostStatusLocked).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, post.ID, u.ID, 0, "locked"); err == nil {
		t.Fatal("comment on locked post should be rejected")
	}
}

func TestListByPostDeletedPost(t *testing.T) {
	ctx := context.Background()
	svc, b := newCommentTestService(t)
	u := seedUser(t, b.db, "u1")
	cat := seedCategory(t, b.db)
	post := &model.Post{CategoryID: cat.ID, UserID: u.ID, Title: "t", Content: "c"}
	if err := b.db.Create(post).Error; err != nil {
		t.Fatal(err)
	}
	if err := b.db.Delete(&model.Post{}, post.ID).Error; err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.ListByPost(ctx, post.ID, u.ID, 1, 20); err == nil {
		t.Fatal("comments of deleted post should return NotFound")
	}
}

func TestCommentLikedBatch(t *testing.T) {
	ctx := context.Background()
	svc, b := newCommentTestService(t)
	u1 := seedUser(t, b.db, "u1")
	u2 := seedUser(t, b.db, "u2")
	cat := seedCategory(t, b.db)
	post := &model.Post{CategoryID: cat.ID, UserID: u1.ID, Title: "t", Content: "c"}
	if err := b.db.Create(post).Error; err != nil {
		t.Fatal(err)
	}
	c1, err := svc.Create(ctx, post.ID, u1.ID, 0, "one")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, post.ID, u1.ID, 0, "two"); err != nil {
		t.Fatal(err)
	}
	if err := b.db.Create(&model.CommentLike{UserID: u2.ID, CommentID: c1.ID}).Error; err != nil {
		t.Fatal(err)
	}
	list, _, err := svc.ListByPost(ctx, post.ID, u2.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("len = %d", len(list))
	}
	for _, c := range list {
		if c.ID == c1.ID && !c.Liked {
			t.Fatal("liked comment should be marked liked")
		}
		if c.ID != c1.ID && c.Liked {
			t.Fatal("unliked comment should not be marked liked")
		}
	}
}
