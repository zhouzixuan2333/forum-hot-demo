package models

import (
	"time"
)

type Like struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;uniqueIndex:idx_user_topic" json:"user_id"`
	TopicID   int64     `gorm:"not null;uniqueIndex:idx_user_topic" json:"topic_id"`
	CreatedAt time.Time `json:"created_at"`
}
