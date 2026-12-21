package model

import (
	"encoding/json"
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
	ID           uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email        string `gorm:"size:100;index" json:"email"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Nickname     string `gorm:"size:50" json:"nickname"`
	Avatar       string `gorm:"size:255" json:"avatar"`
	AvatarColor  string `gorm:"size:7" json:"avatar_color"`
	Signature    string `gorm:"size:200" json:"signature"`
	Role         int8   `gorm:"not null;default:0" json:"role"`
	PostCount    int    `gorm:"not null;default:0" json:"post_count"`
	Exp          int    `gorm:"not null;default:0" json:"exp"`
	Level        int    `gorm:"not null;default:1" json:"level"`
	// CheckinStreak / LastCheckinDate 仅用于签到状态计算，不对外暴露。
	CheckinStreak   int            `gorm:"not null;default:0" json:"-"`
	LastCheckinDate string         `gorm:"size:10;not null;default:''" json:"-"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Self 仅用于序列化控制：为 true 时输出 email（仅本人可见的接口设置），
	// 其他场景（帖子作者、评论作者、群成员、聊天对象等）绝不泄露邮箱。
	Self bool `gorm:"-" json:"-"`

	// 以下为公开主页 / 关注列表按需填充的展示字段（非数据库字段）。
	FollowersCount int `gorm:"-" json:"followers_count"`
	FollowingCount int `gorm:"-" json:"following_count"`
	// 等级进度：仅公开主页填充（指针 + omitempty，避免出现在帖子作者等普通用户 JSON 中）。
	NextLevelExp *int     `gorm:"-" json:"next_level_exp,omitempty"`
	Progress     *float64 `gorm:"-" json:"progress,omitempty"`
}

// MarshalJSON 对非本人场景隐藏 email 字段，避免公开接口批量泄露用户邮箱。
func (u User) MarshalJSON() ([]byte, error) {
	type alias User // 避免递归调用 MarshalJSON
	a := alias(u)
	if u.Self {
		return json.Marshal(&a)
	}
	return json.Marshal(struct {
		*alias
		Email string `json:"email,omitempty"`
	}{alias: &a})
}
