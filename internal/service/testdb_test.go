package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"forum/internal/model"
)

// newTestDB 创建进程内 SQLite 数据库并迁移全部模型，用于 service 层集成测试。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql.DB: %v", err)
	}
	// 内存库必须复用同一连接，避免每个连接看到不同的库
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	if err := db.AutoMigrate(
		&model.User{},
		&model.UserAvatar{},
		&model.Category{},
		&model.Post{},
		&model.Comment{},
		&model.PostLike{},
		&model.CommentLike{},
		&model.PostFavorite{},
		&model.PostSubscription{},
		&model.CategorySubscription{},
		&model.Notification{},
		&model.Conversation{},
		&model.Message{},
		&model.ChatGroup{},
		&model.ChatGroupMember{},
		&model.ChatGroupMessage{},
		&model.AuditLog{},
		&model.ExpLog{},
		&model.CircleMember{},
		&model.Follow{},
		&model.Checkin{},
	); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	return db
}

func seedUser(t *testing.T, db *gorm.DB, username string) *model.User {
	t.Helper()
	u := &model.User{Username: username, Nickname: username, PasswordHash: "x", AvatarColor: "#123456"}
	if err := db.Create(u).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return u
}

func seedCategory(t *testing.T, db *gorm.DB) *model.Category {
	t.Helper()
	c := &model.Category{Name: "c"}
	if err := db.Create(c).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	return c
}
