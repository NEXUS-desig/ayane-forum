package model

import "time"

// Category 版块表模型（圈子复用同一张表，新增成员数与主题色）
type Category struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"size:50;not null" json:"name"`
	Description string    `gorm:"size:255;default:''" json:"description"`
	Color       string    `gorm:"size:7;default:''" json:"color"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	PostCount   int       `gorm:"not null;default:0" json:"post_count"`
	MemberCount int       `gorm:"not null;default:0" json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Joined 当前登录用户是否已加入该圈子（service 层按需填充，非数据库字段）
	Joined bool `gorm:"-" json:"joined"`
}

// CircleMember 圈子成员关系表
type CircleMember struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CategoryID uint64    `gorm:"uniqueIndex:uk_circle_member,priority:1;not null" json:"category_id"`
	UserID     uint64    `gorm:"uniqueIndex:uk_circle_member,priority:2;index;not null" json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}
