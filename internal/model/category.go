package model

import "time"

// Category 版块表模型
type Category struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"size:50;not null" json:"name"`
	Description string    `gorm:"size:200" json:"description"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	PostCount   int       `gorm:"not null;default:0" json:"post_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
