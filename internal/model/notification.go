package model

import "time"

// 通知类型
const (
	NotificationTypeReply   int8 = 0 // 回复
	NotificationTypeLike    int8 = 1 // 点赞
	NotificationTypeMention int8 = 2 // @提及
	NotificationTypeSystem  int8 = 3 // 系统
	NotificationTypeFollow  int8 = 4 // 关注
)

// 通知目标类型
const (
	NotificationTargetPost    int8 = 0 // 帖子
	NotificationTargetComment int8 = 1 // 评论
	NotificationTargetMessage int8 = 2 // 私信
	NotificationTargetUser    int8 = 3 // 用户
)

// Notification 通知记录
type Notification struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64    `gorm:"index:idx_user_read_created,priority:1;not null" json:"user_id"`
	Type       int8      `gorm:"not null;default:0" json:"type"`
	ActorID    *uint64   `gorm:"index" json:"actor_id"`
	TargetType int8      `gorm:"not null;default:0" json:"target_type"`
	TargetID   uint64    `gorm:"not null;default:0" json:"target_id"`
	Read       bool      `gorm:"index:idx_user_read_created,priority:2;not null;default:false" json:"read"`
	CreatedAt  time.Time `gorm:"index:idx_user_read_created,priority:3,sort:desc" json:"created_at"`
}
