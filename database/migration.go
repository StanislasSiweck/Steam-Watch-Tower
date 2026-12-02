package database

import (
	"gorm.io/gorm"

	"watch_tower/pkg/model"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Server{},
		&model.StatusMessage{},
	)
}
