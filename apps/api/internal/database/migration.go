package database

import (
	"github.com/faction-hub/api/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Rank{},
		&models.Permission{},
	)
}
