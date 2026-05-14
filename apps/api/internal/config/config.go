package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	// Server
	Port string

	// Database
	DatabaseURL string

	// Redis
	RedisURL      string
	RedisPassword string

	// JWT
	JWTSecret        string
	AccessTokenTTL   time.Duration // default 15m
	RefreshTokenTTL  time.Duration // default 7d

	// Storage
	StorageType   string // local | s3 | minio
	UploadDir     string
	BaseURL       string

	// Allowed origins (comma-separated or single)
	AllowedOrigins []string
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// Load reads environment variables and returns a Config.
func Load() Config {
	expH := getEnvInt("JWT_EXPIRY_HOURS", 168)
	accessTTL := time.Duration(getEnvInt("ACCESS_TOKEN_TTL_MINUTES", 15)) * time.Minute
	refreshTTL := time.Duration(expH) * time.Hour

	return Config{
		Port:           getEnv("PORT", "8081"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/socialai?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		JWTSecret:     getEnv("JWT_SECRET", "dev-secret-change-me-in-production"),
		AccessTokenTTL:  accessTTL,
		RefreshTokenTTL: refreshTTL,
		StorageType:   getEnv("STORAGE_TYPE", "local"),
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
		BaseURL:       getEnv("BASE_URL", "http://localhost:8081"),
		AllowedOrigins: parseOrigins(getEnv("ALLOWED_ORIGINS", "http://localhost:3000")),
	}
}

func parseOrigins(val string) []string {
	if val == "" {
		return []string{"http://localhost:3000"}
	}
	return []string{val}
}
