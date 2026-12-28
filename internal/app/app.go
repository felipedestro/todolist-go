package app

import (
	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/felipedestro/todolist/api/internal/database"
	"gorm.io/gorm"
)

type App struct {
	Config config.Config
	DB     *gorm.DB
}

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		return nil, err
	}

	return &App{
		Config: cfg,
		DB:     db,
	}, nil
}

func (a *App) Close() error {
	connection, err := a.DB.DB()
	if err != nil {
		return err
	}

	return connection.Close()
}
