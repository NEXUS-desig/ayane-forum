package model

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论表模型，parent_id 自引用实现楼中楼
type Comment struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID    uint64         `gorm:"index:idx_post_floor,priority:1" json:"post_id"`
	UserID    uint64         `gorm:"index" json:"user_id"`
	ParentID  *uint64        `gorm:"index" json:"parent_id"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	LikeCount int            `gorm:"not null;default:0" json:"like_count"`
	Floor     int            `gorm:"index:idx_post_floor,priority:2" json:"floor"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联展示字段（service 层批量填充，非数据库字段）
	Author     *User `gorm:"-" json:"author,omitempty"`
	Liked      bool  `gorm:"-" json:"liked"`
	ReplyCount int   `gorm:"-" json:"reply_count"`
}
