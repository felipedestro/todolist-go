// Package config gerencia as configurações da aplicação
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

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
	DBTimeout  time.Duration
}

type ServerConfig struct {
	Port int
}

type RateLimitConfig struct {
	Interval    time.Duration
	Burst       int
	MaxVisitors int
}

type Config struct {
	AppEnv    string
	Server    ServerConfig
	Google    GoogleConfig
	Cookie    CookieConfig
	Database  DatabaseConfig
	RateLimit RateLimitConfig
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		return Config{}, fmt.Errorf("erro ao ler arquivo .env: %w", err)
	}

	timeout := os.Getenv("DB_TIMEOUT")

	if timeout == "" {
		timeout = "5s"
	}

	dbTimeout, err := time.ParseDuration(timeout)
	if err != nil {
		return Config{}, fmt.Errorf("erro ao converter DB_TIMEOUT para time.Duration: %w", err)
	}

	if dbTimeout <= 0 {
		return Config{}, fmt.Errorf("DB_TIMEOUT deve ser positivo")
	}

	server := os.Getenv("SERVER_PORT")

	if server == "" {
		server = "8080"
	}

	port, err := strconv.Atoi(server)

	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("SERVER_PORT inválida: %q", server)
	}

	rateInterval := os.Getenv("RATE_LIMIT_INTERVAL")
	if rateInterval == "" {
		rateInterval = "12s"
	}

	interval, err := time.ParseDuration(rateInterval)
	if err != nil || interval <= 0 {
		return Config{}, fmt.Errorf(
			"RATE_LIMIT_INTERVAL inválido: %q",
			rateInterval,
		)
	}

	rateBurst := os.Getenv("RATE_LIMIT_BURST")
	if rateBurst == "" {
		rateBurst = "5"
	}

	burst, err := strconv.Atoi(rateBurst)
	if err != nil || burst < 1 || burst > 100 {
		return Config{}, fmt.Errorf(
			"RATE_LIMIT_BURST inválido: %q",
			rateBurst,
		)
	}

	rateMaxVisitors := os.Getenv("RATE_LIMIT_MAX_VISITORS")
	if rateMaxVisitors == "" {
		rateMaxVisitors = "10000"
	}

	maxVisitors, err := strconv.Atoi(rateMaxVisitors)
	if err != nil || maxVisitors < 1 || maxVisitors > 10_000 {
		return Config{}, fmt.Errorf(
			"RATE_LIMIT_MAX_VISITORS inválido: %q",
			rateMaxVisitors,
		)
	}

	cfg := Config{
		AppEnv: os.Getenv("APP_ENV"),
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
			DBSSLMode:  os.Getenv("DB_SSLMODE"),
			DBTimeout:  dbTimeout, // Definindo um timeout padrão de 5 segundos para conexões com o banco de dados
		},
		Server: ServerConfig{
			Port: port,
		},
		RateLimit: RateLimitConfig{
			Interval:    interval,
			Burst:       burst,
			MaxVisitors: maxVisitors,
		},
	}

	if cfg.AppEnv == "" {
		return Config{}, fmt.Errorf("variável de ambiente APP_ENV não definida")
	}

	if cfg.Google.GoogleClientID == "" || cfg.Google.GoogleClientSecret == "" || cfg.Google.GoogleCallbackURL == "" {
		return Config{}, fmt.Errorf("configurações do Google OAuth incompletas")
	}

	if cfg.Cookie.CookieSecret == "" || cfg.Cookie.CookieEncryptionKey == "" {
		return Config{}, fmt.Errorf("configurações de cookies incompletas")
	}

	if cfg.Database.DBHost == "" ||
		cfg.Database.DBPort == "" ||
		cfg.Database.DBUser == "" ||
		cfg.Database.DBPassword == "" ||
		cfg.Database.DBName == "" ||
		cfg.Database.DBSSLMode == "" {
		return Config{}, fmt.Errorf("configurações do banco de dados incompletas")
	}

	return cfg, nil
}

func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}
