package model

import "time"

// PostLike 帖子点赞记录，user_id + post_id 联合主键
type PostLike struct {
	UserID    uint64    `gorm:"primaryKey" json:"user_id"`
	PostID    uint64    `gorm:"primaryKey" json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (PostLike) TableName() string { return "post_likes" }

// CommentLike 评论点赞记录，user_id + comment_id 联合主键
type CommentLike struct {
	UserID    uint64    `gorm:"primaryKey" json:"user_id"`
	CommentID uint64    `gorm:"primaryKey" json:"comment_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (CommentLike) TableName() string { return "comment_likes" }
