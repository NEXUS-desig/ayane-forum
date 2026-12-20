package model

import (
	"time"
)

// Conversation 单聊会话，user1_id < user2_id 规范化，避免双向建会话
type Conversation struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	User1ID       uint64    `gorm:"column:user1_id;not null;uniqueIndex:uniq_user_pair,priority:1" json:"user1_id"`
	User2ID       uint64    `gorm:"column:user2_id;not null;uniqueIndex:uniq_user_pair,priority:2" json:"user2_id"`
	LastMessageAt time.Time `gorm:"column:last_message_at;index:idx_last_msg_at" json:"last_message_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// 富字段（service 层填充，非数据库字段）
	LastMessage     string `gorm:"-" json:"last_message"`
	UnreadCount     int    `gorm:"-" json:"unread_count"`
	OtherUser       *User  `gorm:"-" json:"other_user,omitempty"`
	LastMessageUser *User  `gorm:"-" json:"last_message_user,omitempty"`
}

// Message 单聊消息，read_at 为 null 表示未读，recalled_at 非 null 表示已撤回
type Message struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ConversationID uint64     `gorm:"column:conversation_id;not null;index:idx_conv_created,priority:1" json:"conversation_id"`
	SenderID       uint64     `gorm:"column:sender_id;not null" json:"sender_id"`
	Content        string     `gorm:"type:text;not null" json:"content"`
	ReadAt         *time.Time `gorm:"column:read_at" json:"read_at"`
	RecalledAt     *time.Time `gorm:"column:recalled_at" json:"recalled_at"`
	CreatedAt      time.Time  `gorm:"index:idx_conv_created,priority:2" json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// 富字段（service 层填充，非数据库字段）
	IsRead bool `gorm:"-" json:"is_read"`
}
