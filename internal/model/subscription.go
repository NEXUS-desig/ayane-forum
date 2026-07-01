package model

import "time"

// CategorySubscription 版块订阅记录，user_id + category_id 联合主键
type CategorySubscription struct {
	UserID     uint64    `gorm:"primaryKey" json:"user_id"`
	CategoryID uint64    `gorm:"primaryKey" json:"category_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (CategorySubscription) TableName() string { return "category_subscriptions" }

// PostSubscription 帖子订阅记录，user_id + post_id 联合主键
type PostSubscription struct {
	UserID    uint64    `gorm:"primaryKey" json:"user_id"`
	PostID    uint64    `gorm:"primaryKey" json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (PostSubscription) TableName() string { return "post_subscriptions" }
