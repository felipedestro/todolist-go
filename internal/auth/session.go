package auth

import (
	"encoding/hex"
	"fmt"
	"net/http"

	"github.com/felipedestro/todolist/api/internal/config"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth/gothic"
)

func SetupSession(cfg config.Config) error {
	authKey, err := hex.DecodeString(cfg.Cookie.CookieSecret)
	if err != nil {
		return fmt.Errorf("erro ao decodificar chave: %w", err)
	}

	if len(authKey) != 32 {
		return fmt.Errorf("chave de autenticação deve ter 32 bytes")
	}

	encryptionKey, err := hex.DecodeString(cfg.Cookie.CookieEncryptionKey)
	if err != nil {
		return fmt.Errorf("erro ao decodificar chave de encriptação: %w", err)
	}

	if len(encryptionKey) != 32 {
		return fmt.Errorf("chave de encriptação deve ter 32 bytes")
	}

	store := sessions.NewCookieStore(authKey, encryptionKey)

	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	gothic.Store = store

	return nil
}
