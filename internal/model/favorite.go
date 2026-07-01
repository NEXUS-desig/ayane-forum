package model

import "time"

// PostFavorite 帖子收藏记录，user_id + post_id 联合主键
type PostFavorite struct {
	UserID    uint64    `gorm:"primaryKey" json:"user_id"`
	PostID    uint64    `gorm:"primaryKey" json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (PostFavorite) TableName() string { return "post_favorites" }
