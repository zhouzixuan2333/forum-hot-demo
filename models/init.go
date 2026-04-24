package models

import (
	"fmt"
	"log"

	"forum-hot-demo/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect db: %w", err)
	}
	DB = db
	log.Println("DB connected")
	return nil
}

func AutoMigrate() error {
	return DB.AutoMigrate(&User{}, &Topic{}, &Like{}, &Comment{}, &HeatLog{})
}
