package database

import (
	"github.com/ai-page-creator/server/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Connect opens the MySQL database and runs migrations.
func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&models.User{}, &models.App{}, &models.ChatHistory{}); err != nil {
		return nil, err
	}

	return db, nil
}
