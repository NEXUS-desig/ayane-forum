package model

import "time"

// Checkin 每日签到记录，checkin_date 为北京时间 YYYY-MM-DD，(user_id, checkin_date) 唯一。
type Checkin struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64    `gorm:"uniqueIndex:uk_checkin_user_date,priority:1;index;not null" json:"user_id"`
	CheckinDate string    `gorm:"size:10;uniqueIndex:uk_checkin_user_date,priority:2;index;not null" json:"checkin_date"`
	CreatedAt   time.Time `json:"created_at"`
}
