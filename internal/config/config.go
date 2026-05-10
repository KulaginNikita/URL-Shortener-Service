package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort       string
	BaseURL        string
	PostgresDSN    string
	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	CacheTTL       time.Duration
	ShutdownTimout time.Duration
}

func Load() Config {
	port := env("HTTP_PORT", "8080")
	cacheTTLSeconds := envInt("CACHE_TTL_SECONDS", 300)

	return Config{
		HTTPPort:       port,
		BaseURL:        env("BASE_URL", "http://localhost:"+port),
		PostgresDSN:    env("POSTGRES_DSN", "postgres://shortener:shortener@localhost:5432/shortener?sslmode=disable"),
		RedisAddr:      env("REDIS_ADDR", "localhost:6379"),
		RedisPassword:  env("REDIS_PASSWORD", ""),
		RedisDB:        envInt("REDIS_DB", 0),
		CacheTTL:       time.Duration(cacheTTLSeconds) * time.Second,
		ShutdownTimout: 10 * time.Second,
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
