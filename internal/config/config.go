package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	CORS     CORSConfig
	AI       AIConfig
}

// AppConfig contains values that describe this running API process.
type AppConfig struct {
	Env     string
	Port    string
	Version string
}

// DatabaseConfig contains the PostgreSQL connection string.
type DatabaseConfig struct {
	URL string
}

// JWTConfig keeps token secrets and expiration durations together.
type JWTConfig struct {
	AccessSecret     string
	RefreshSecret    string
	AccessExpiresIn  time.Duration
	RefreshExpiresIn time.Duration
}

// CORSConfig controls which frontend origins may call this API from browsers.
type CORSConfig struct {
	AllowedOrigins []string
}

// AIConfig describes the configured AI provider. The mock provider can be used
// while building the core backend before integrating a real provider.
type AIConfig struct {
	Provider         string
	APIKey           string
	Model            string
	Timeout          time.Duration
	DailyReviewLimit int
}

// Load reads environment variables and returns a validated Config. Required
// values fail fast so startup problems are visible immediately.
func Load() (Config, error) {
	cfg := Config{
		App: AppConfig{
			Env:     env("APP_ENV", "development"),
			Port:    env("APP_PORT", "8080"),
			Version: env("APP_VERSION", "1.0.0"),
		},
		Database: DatabaseConfig{
			URL: env("DATABASE_URL", ""),
		},
		JWT: JWTConfig{
			AccessSecret:  env("JWT_ACCESS_SECRET", ""),
			RefreshSecret: env("JWT_REFRESH_SECRET", ""),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitCSV(env("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		AI: AIConfig{
			Provider:         env("AI_PROVIDER", "mock"),
			APIKey:           env("AI_API_KEY", ""),
			Model:            env("AI_MODEL", "gpt-4o-mini"),
			DailyReviewLimit: envInt("AI_DAILY_REVIEW_LIMIT", 3),
		},
	}

	cfg.JWT.AccessExpiresIn = envDuration("JWT_ACCESS_EXPIRES_IN", 15*time.Minute)
	cfg.JWT.RefreshExpiresIn = envDuration("JWT_REFRESH_EXPIRES_IN", 7*24*time.Hour)
	cfg.AI.Timeout = envDuration("AI_TIMEOUT_SECONDS", 30*time.Second)

	if cfg.Database.URL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.JWT.AccessSecret == "" {
		return cfg, errors.New("JWT_ACCESS_SECRET is required")
	}
	if cfg.JWT.RefreshSecret == "" {
		return cfg, errors.New("JWT_REFRESH_SECRET is required")
	}
	if err := validateCORS(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

// env returns an environment value or a fallback when it is empty.
func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

// envInt parses an integer environment variable with a safe fallback.
func envInt(key string, fallback int) int {
	raw := env(key, "")
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

// envDuration accepts either Go duration strings like "15m" or plain seconds.
func envDuration(key string, fallback time.Duration) time.Duration {
	raw := env(key, "")
	if raw == "" {
		return fallback
	}
	if seconds, err := strconv.Atoi(raw); err == nil {
		return time.Duration(seconds) * time.Second
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}

// splitCSV converts comma-separated env values into a clean string slice.
func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func validateCORS(cfg Config) error {
	if cfg.App.Env != "production" {
		return nil
	}
	for _, origin := range cfg.CORS.AllowedOrigins {
		if origin == "*" {
			return errors.New("CORS_ALLOWED_ORIGINS cannot contain * in production")
		}
		if strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1") {
			return errors.New("CORS_ALLOWED_ORIGINS cannot contain local origins in production")
		}
	}
	return nil
}
