package model

import "time"

// Follow 关注关系表：(follower_id, followee_id) 唯一。
type Follow struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	FollowerID uint64    `gorm:"uniqueIndex:uk_follow,priority:1;not null" json:"follower_id"`
	FolloweeID uint64    `gorm:"uniqueIndex:uk_follow,priority:2;index;not null" json:"followee_id"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}
