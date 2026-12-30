package database

import (
	"fmt"

	"github.com/felipedestro/todolist/api/internal/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.User{},
		&model.SocialAccount{},
		&model.Session{},
	)
	if err != nil {
		return fmt.Errorf("erro ao executar migrations: %w", err)
	}

	return nil
}
