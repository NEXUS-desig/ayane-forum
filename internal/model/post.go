package model

import (
	"time"

	"gorm.io/gorm"
)

// 帖子状态
const (
	PostStatusNormal  int8 = 0 // 正常
	PostStatusLocked  int8 = 1 // 锁定
	PostStatusEssence int8 = 2 // 精华
)

// Post 帖子表模型
type Post struct {
	ID              uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	CategoryID      uint64         `gorm:"index:idx_cat_reply,priority:1" json:"category_id"`
	UserID          uint64         `gorm:"index" json:"user_id"`
	Title           string         `gorm:"size:100;not null" json:"title"`
	Content         string         `gorm:"type:text" json:"content"`
	ReplyCount      int            `gorm:"not null;default:0" json:"reply_count"`
	ViewCount       int            `gorm:"not null;default:0" json:"view_count"`
	LikeCount       int            `gorm:"not null;default:0" json:"like_count"`
	FavoriteCount   int            `gorm:"not null;default:0" json:"favorite_count"`
	LastReplyAt     time.Time      `gorm:"index:idx_cat_reply,priority:2,sort:desc" json:"last_reply_at"`
	LastReplyUserID *uint64        `gorm:"index" json:"last_reply_user_id"`
	Status          int8           `gorm:"not null;default:0" json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	// 当前用户互动状态（service 层填充，非数据库字段）
	Liked      bool `gorm:"-" json:"liked"`
	Favorited  bool `gorm:"-" json:"favorited"`
	Subscribed bool `gorm:"-" json:"subscribed"`

	// 关联展示字段（service 层批量填充，非数据库字段）
	Author        *User     `gorm:"-" json:"author,omitempty"`
	Category      *Category `gorm:"-" json:"category,omitempty"`
	LastReplyUser *User     `gorm:"-" json:"last_reply_user,omitempty"`
	Circle        *Circle   `gorm:"-" json:"circle,omitempty"`
}

// Circle 动态流中帖子的圈子简要信息（非数据库表）
type Circle struct {
	ID    uint64 `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}
