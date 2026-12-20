package model

import "time"

// UserAvatar 用户历史头像记录
type UserAvatar struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"not null;index:idx_user_created,priority:1" json:"user_id"`
	Avatar    string    `gorm:"size:255;not null" json:"avatar"`
	CreatedAt time.Time `gorm:"index:idx_user_created,priority:2" json:"created_at"`
}
