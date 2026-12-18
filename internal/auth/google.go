// Package auth
package auth

import (
	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

type CookieHandler struct {
	secret []byte
}

func NewCookieHandler(secret []byte) *CookieHandler {
	return &CookieHandler{
		secret: []byte(secret),
	}
}

func SetupGoogle(cfg config.Config) {
	goth.UseProviders(
		google.New(
			cfg.Google.GoogleClientID,
			cfg.Google.GoogleClientSecret,
			cfg.Google.GoogleCallbackURL,
			"email",
			"profile",
		),
	)
}
