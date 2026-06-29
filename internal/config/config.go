package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    string
	JWTExpiry    time.Duration
	CorsOrigins  string
	DeepSeekKey  string
	OpenAIKey    string
	Environment  string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/portalciudadano?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "super-secret-key-change-in-production"),
		JWTExpiry:   time.Duration(getEnvInt("JWT_EXPIRY_HOURS", 72)) * time.Hour,
		CorsOrigins: getEnv("CORS_ORIGINS", "*"),
		DeepSeekKey: getEnv("DEEPSEEK_API_KEY", ""),
		OpenAIKey:   getEnv("OPENAI_API_KEY", ""),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
