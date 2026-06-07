package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Mode            string
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
	Port            string
	MigrationsDir   string
	RedisAddr       string
	AppURL          string
	PaymentProvider string
}

func Load() (Config, error) {
	cfg := Config{
		Mode:            env("SAAS_MODE", "organization"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		Port:            env("PORT", "8080"),
		MigrationsDir:   env("MIGRATIONS_DIR", "db/migrations"),
		RedisAddr:       env("REDIS_ADDR", "redis:6379"),
		AppURL:          env("APP_URL", "http://localhost:3000"),
		PaymentProvider: env("PAYMENT_PROVIDER", "mock"),
		CookieSecure:    os.Getenv("COOKIE_SECURE") == "true",
	}
	if cfg.Mode != "organization" && cfg.Mode != "individual" {
		return Config{}, fmt.Errorf("SAAS_MODE must be organization or individual")
	}
	if cfg.PaymentProvider != "mock" {
		return Config{}, fmt.Errorf("PAYMENT_PROVIDER %q is not configured; only mock is available", cfg.PaymentProvider)
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
	}
	var err error
	if cfg.AccessTokenTTL, err = time.ParseDuration(env("ACCESS_TOKEN_TTL", "15m")); err != nil {
		return Config{}, fmt.Errorf("ACCESS_TOKEN_TTL: %w", err)
	}
	if cfg.RefreshTokenTTL, err = time.ParseDuration(env("REFRESH_TOKEN_TTL", "720h")); err != nil {
		return Config{}, fmt.Errorf("REFRESH_TOKEN_TTL: %w", err)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
