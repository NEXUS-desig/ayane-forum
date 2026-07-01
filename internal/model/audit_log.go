package model

import "time"

// 审计动作标识
const (
	AuditActionPostDelete     = "post.delete"
	AuditActionCommentDelete  = "comment.delete"
	AuditActionUserRole       = "user.role"
	AuditActionGroupDisband   = "group.disband"
	AuditActionGroupKick      = "group.kick"
	AuditActionCategoryCreate = "category.create"
	AuditActionCategoryUpdate = "category.update"
	AuditActionCategoryDelete = "category.delete"
)

// 审计目标类型（spec §3.1：post / user / group / category）
const (
	AuditTargetPost     = "post"
	AuditTargetUser     = "user"
	AuditTargetGroup    = "group"
	AuditTargetCategory = "category"
)

// AuditLog 审计日志，异步写入，记录关键管理操作
type AuditLog struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64    `gorm:"index:idx_audit_user_created,priority:1" json:"user_id"`
	Action     string    `gorm:"size:50;not null" json:"action"`
	TargetType string    `gorm:"size:20;not null;index:idx_audit_target,priority:1" json:"target_type"`
	TargetID   uint64    `gorm:"index:idx_audit_target,priority:2" json:"target_id"`
	Detail     string    `gorm:"type:text" json:"detail"`
	IP         string    `gorm:"size:45" json:"ip"`
	CreatedAt  time.Time `gorm:"index:idx_audit_user_created,priority:2" json:"created_at"`
}

// TableName 表名
func (AuditLog) TableName() string {
	return "audit_logs"
}
