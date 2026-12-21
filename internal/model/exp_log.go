package model

import "time"

// 经验来源 reason 常量
const (
	ExpReasonPostCreate    = "post_create"
	ExpReasonCommentCreate = "comment_create"
	ExpReasonPostLiked     = "post_liked"
	ExpReasonCommentLiked  = "comment_liked"
	ExpReasonCheckin       = "checkin"
)

// ExpLog 经验变更流水。(user_id, reason, ref_id) 唯一，用于防止同一事件重复加经验。
type ExpLog struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"uniqueIndex:uk_exp_user_reason_ref,priority:1;index:idx_exp_user_created,priority:1;not null" json:"user_id"`
	Amount    int       `gorm:"not null" json:"amount"`
	Reason    string    `gorm:"size:40;uniqueIndex:uk_exp_user_reason_ref,priority:2;index:idx_exp_reason_created,priority:1;not null" json:"reason"`
	RefID     string    `gorm:"size:64;uniqueIndex:uk_exp_user_reason_ref,priority:3;not null;default:''" json:"ref_id"`
	CreatedAt time.Time `gorm:"index:idx_exp_user_created,priority:2,sort:desc;index:idx_exp_reason_created,priority:2,sort:desc" json:"created_at"`
}
