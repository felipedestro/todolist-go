package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type GoogleConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	GoogleCallbackURL  string
}

type CookieConfig struct {
	CookieSecret        string
	CookieEncryptionKey string
}

type DatabaseConfig struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
}

type Config struct {
	Google   GoogleConfig
	Cookie   CookieConfig
	Database DatabaseConfig
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("Erro ao ler arquivo .env: %w", err)
	}

	cfg := Config{
		Google: GoogleConfig{
			GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			GoogleCallbackURL:  os.Getenv("GOOGLE_CALLBACK_URL"),
		},
		Cookie: CookieConfig{
			CookieSecret:        os.Getenv("COOKIE_SECRET"),
			CookieEncryptionKey: os.Getenv("COOKIE_ENCRYPTION_KEY"),
		},
		Database: DatabaseConfig{
			DBHost:     os.Getenv("DB_HOST"),
			DBPort:     os.Getenv("DB_PORT"),
			DBUser:     os.Getenv("DB_USER"),
			DBPassword: os.Getenv("DB_PASSWORD"),
			DBName:     os.Getenv("DB_NAME"),
			DBSSLMode:  os.Getenv("DB_SSL_MODE"),
		},
	}

	if cfg.Google.GoogleClientID == "" || cfg.Google.GoogleClientSecret == "" || cfg.Google.GoogleCallbackURL == "" {
		return Config{}, fmt.Errorf("Configurações do Google OAuth incompletas")
	}

	if cfg.Cookie.CookieSecret == "" || cfg.Cookie.CookieEncryptionKey == "" {
		return Config{}, fmt.Errorf("Configurações de cookies incompletas")
	}

	if cfg.Database.DBHost == "" ||
		cfg.Database.DBPort == "" ||
		cfg.Database.DBUser == "" ||
		cfg.Database.DBPassword == "" ||
		cfg.Database.DBName == "" ||
		cfg.Database.DBSSLMode == "" {
		return Config{}, fmt.Errorf("Configurações do banco de dados incompletas")
	}

	return cfg, nil
}
