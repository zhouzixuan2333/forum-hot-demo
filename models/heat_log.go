package models

import (
	"time"
)

type HeatLog struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TopicID   int64     `gorm:"not null;index" json:"topic_id"`
	Delta     int       `gorm:"not null" json:"delta"`
	Reason    string    `gorm:"type:varchar(50)" json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}
