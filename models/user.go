package models

import (
	"time"
)

type User struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Nickname     string    `gorm:"type:varchar(100)" json:"nickname"`
	Avatar       string    `gorm:"type:varchar(500)" json:"avatar"`
	CreatedAt    time.Time `json:"created_at"`
}
