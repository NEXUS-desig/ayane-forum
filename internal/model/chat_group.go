package model

import "time"

// ChatGroup 群聊
type ChatGroup struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string    `gorm:"type:varchar(50);not null" json:"name"`
	OwnerID       uint64    `gorm:"index;not null" json:"owner_id"`
	AvatarColor   string    `gorm:"type:varchar(7);not null" json:"avatar_color"`
	Announcement  *string   `gorm:"type:varchar(200)" json:"announcement"`
	MemberCount   int       `gorm:"not null;default:0" json:"member_count"`
	LastMessageAt time.Time `gorm:"index;not null" json:"last_message_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// 富字段（service 层填充，非数据库字段）
	UnreadCount int               `gorm:"-" json:"unread_count,omitempty"`
	LastMessage *ChatGroupMessage `gorm:"-" json:"last_message,omitempty"`
}

// ChatGroupMember 群成员
type ChatGroupMember struct {
	ID       uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupID  uint64    `gorm:"index;uniqueIndex:idx_group_user,priority:1;not null" json:"group_id"`
	UserID   uint64    `gorm:"index;uniqueIndex:idx_group_user,priority:2;not null" json:"user_id"`
	Role     int8      `gorm:"not null;default:0" json:"role"`
	JoinedAt time.Time `gorm:"not null" json:"joined_at"`
}

// ChatGroupMessage 群消息，recalled_at 非 null 表示已撤回
type ChatGroupMessage struct {
	ID         uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupID    uint64     `gorm:"index:idx_group_created,priority:1;not null" json:"group_id"`
	SenderID   uint64     `gorm:"not null" json:"sender_id"`
	Content    string     `gorm:"type:text;not null" json:"content"`
	RecalledAt *time.Time `gorm:"column:recalled_at" json:"recalled_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// 富字段（service 层填充，非数据库字段）
	Sender *User `gorm:"-" json:"sender,omitempty"`
}

// 群成员角色（与 user.go 的站点角色常量区分，加 Group 前缀）
const (
	GroupRoleMember int8 = 0 // 普通成员
	GroupRoleAdmin  int8 = 1 // 管理员
	GroupRoleOwner  int8 = 2 // 群主
)
