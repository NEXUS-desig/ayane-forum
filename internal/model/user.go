package model

import (
	"time"

	"gorm.io/gorm"
)

// 角色常量
const (
	RoleUser  int8 = 0 // 普通用户
	RoleMod   int8 = 1 // 版主
	RoleAdmin int8 = 2 // 管理员
)

// User 用户表模型
type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email        string         `gorm:"size:100;index" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Nickname     string         `gorm:"size:50" json:"nickname"`
	Avatar       string         `gorm:"size:255" json:"avatar"`
	AvatarColor  string         `gorm:"size:7" json:"avatar_color"`
	Role         int8           `gorm:"not null;default:0" json:"role"`
	Signature    string         `gorm:"size:200" json:"signature"`
	PostCount    int            `gorm:"not null;default:0" json:"post_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
