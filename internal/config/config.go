package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GoogleClientID      string
	GoogleClientSecret  string
	GoogleCallbackURL   string
	CookieSecret        string
	CookieEncryptionKey string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("Erro ao ler arquivo .env: %w", err)
	}

	cfg := Config{
		GoogleClientID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleCallbackURL:   os.Getenv("GOOGLE_CALLBACK_URL"),
		CookieSecret:        os.Getenv("COOKIE_SECRET"),
		CookieEncryptionKey: os.Getenv("COOKIE_ENCRYPTION_KEY"),
	}

	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" || cfg.GoogleCallbackURL == "" {
		return Config{}, fmt.Errorf("Configurações do Google OAuth incompletas")
	}

	if cfg.CookieSecret == "" || cfg.CookieEncryptionKey == "" {
		return Config{}, fmt.Errorf("Configurações de cookies incompletas")
	}

	return cfg, nil
}
