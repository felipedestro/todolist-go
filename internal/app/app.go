package app

import (
	"github.com/alexedwards/scs/v2"
	"github.com/felipedestro/todolist/api/internal/auth"
	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/felipedestro/todolist/api/internal/database"
	"github.com/felipedestro/todolist/api/internal/middleware"
	"github.com/felipedestro/todolist/api/internal/repository"
	"github.com/felipedestro/todolist/api/internal/services"
	"gorm.io/gorm"
)

type App struct {
	Config         config.Config
	DB             *gorm.DB
	AuthHandler    *auth.AuthHandler
	SessionManager *scs.SessionManager
	AuthMiddleware *middleware.AuthMiddleware
}

func New() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	auth.SetupGoogle(cfg)

	if err := auth.SetupSession(cfg); err != nil {
		return nil, err
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		return nil, err
	}

	userRepository := repository.NewUserRepository(db)
	socialAccountRepository := repository.NewSocialAccountRepository(db)

	sessionManager, err := auth.NewSessionManager(db, cfg)
	if err != nil {
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}

		return nil, err
	}

	authService := services.NewAuthService(db, userRepository, socialAccountRepository)
	authMiddleware := middleware.NewAuthMiddleware(sessionManager, authService)
	authHandler := auth.NewAuthHandler(authService, sessionManager)

	return &App{
		Config:         cfg,
		DB:             db,
		AuthHandler:    authHandler,
		SessionManager: sessionManager,
		AuthMiddleware: authMiddleware,
	}, nil
}

func (a *App) Close() error {
	connection, err := a.DB.DB()
	if err != nil {
		return err
	}

	return connection.Close()
}
