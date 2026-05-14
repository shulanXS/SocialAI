package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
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

var (
	cfgLoaded Config
	loadOnce  sync.Once
)

// Load reads environment variables and returns a Config.
// It uses sync.Once so the config is loaded only once.
func Load() Config {
	loadOnce.Do(func() {
		cfgLoaded = loadConfig()
	})
	return cfgLoaded
}

func loadConfig() Config {
	expH := getEnvInt("JWT_EXPIRY_HOURS", 168)
	accessTTL := time.Duration(getEnvInt("ACCESS_TOKEN_TTL_MINUTES", 15)) * time.Minute
	refreshTTL := time.Duration(expH) * time.Hour

	return Config{
		Port:            getEnv("PORT", "8081"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/socialai?sslmode=disable"),
		RedisURL:       getEnv("REDIS_URL", "localhost:6379"),
		RedisPassword:  getEnv("REDIS_PASSWORD", ""),
		JWTSecret:      getEnvOrFail("JWT_SECRET"),
		AccessTokenTTL:  accessTTL,
		RefreshTokenTTL: refreshTTL,
		StorageType:    getEnv("STORAGE_TYPE", "local"),
		UploadDir:      getEnv("UPLOAD_DIR", "./uploads"),
		BaseURL:        getEnv("BASE_URL", "http://localhost:8081"),
		AllowedOrigins: parseOrigins(getEnv("ALLOWED_ORIGINS", "")),
	}
}

func getEnvOrFail(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("FATAL: %s environment variable is not set", key)
	}
	return v
}

func parseOrigins(val string) []string {
	if val == "" {
		return []string{"http://localhost:3000"}
	}
	origins := strings.Split(val, ",")
	result := make([]string, 0, len(origins))
	for _, o := range origins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return []string{"http://localhost:3000"}
	}
	return result
}
