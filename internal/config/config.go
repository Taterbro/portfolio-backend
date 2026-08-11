package config

import (
	"errors"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Env               string
	DatabaseUrl       string
	GoogleKey         string
	GoogleSecret      string
	SessionSecret     string
	MyEmail           string
	GoogleRedirectUrl string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	// if err != nil {
	// 	slog.Error("Failed to load .env", "error", err)
	// 	return nil, err
	// }
	cfg := &Config{
		Env:               os.Getenv("APP_ENV"),
		DatabaseUrl:       os.Getenv("DATABASE_URL"),
		GoogleKey:         os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleSecret:      os.Getenv("GOOGLE_CLIENT_SECRET"),
		SessionSecret:     os.Getenv("SESSION_SECRET"),
		MyEmail:           os.Getenv("MY_EMAIL"),
		GoogleRedirectUrl: os.Getenv("GOOGLE_REDIRECT_URL"),
	}
	if cfg.Env == "" {
		return nil, errors.New("environment variable missing: APP_ENV")
	}
	if cfg.DatabaseUrl == "" {
		return nil, errors.New("environment variable missing: DATABASE_URL")
	}
	if cfg.GoogleKey == "" {
		return nil, errors.New("environment variable missing: GOOGLE_CLIENT_ID")
	}
	if cfg.GoogleSecret == "" {
		return nil, errors.New("environment variable missing: GOOGLE_CLIENT_SECRET")
	}
	if cfg.SessionSecret == "" {
		return nil, errors.New("environment variable missing: SESSION_SECRET")
	}
	if cfg.MyEmail == "" {
		return nil, errors.New("environment variable missing: MY_EMAIL")
	}
	if cfg.GoogleRedirectUrl == "" {
		return nil, errors.New("environment variable missing: GOOGLE_REDIRECT_URL")
	}
	slog.Info("all environment variables loaded successfully")
	return cfg, nil
}
