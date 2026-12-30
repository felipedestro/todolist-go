package auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
	"github.com/felipedestro/todolist/api/internal/config"
	"gorm.io/gorm"
)

func NewSessionManager(db *gorm.DB, cfg config.Config) (*scs.SessionManager, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter conexão SQL: %w", err)
	}

	sessionManager := scs.New()

	store := postgresstore.New(sqlDB)

	sessionManager.Store = store
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.IdleTimeout = 2 * time.Hour
	sessionManager.Cookie.Name = "todolist_session"
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.Secure = cfg.IsProduction()
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode
	sessionManager.Cookie.Path = "/"
	sessionManager.Cookie.Persist = true

	return sessionManager, nil
}
