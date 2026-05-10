package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName              string
	AppPort              string
	AppEnv               string
	AppOrigin            string
	DatabaseURL          string
	JWTSecret            string
	JWTRefreshSecret     string
	JWTAccessTTLMinutes  int
	JWTRefreshTTLHours   int
	RedisURL             string
	AdminAllowlist       []string
	SentryDSN            string
}

func Load() Config {
	// Try loading .env from current dir and parent dirs (so it works from cmd/api too)
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	return Config{
		AppName:             getEnv("APP_NAME", "CinemaDesk API"),
		AppPort:             getEnv("APP_PORT", "8080"),
		AppEnv:              getEnv("APP_ENV", "development"),
		AppOrigin:           getEnv("APP_ORIGIN", "*"),
		DatabaseURL:         getEnv("DATABASE_URL", ""),
		JWTSecret:           getEnv("JWT_SECRET", "super-secret-access-key"),
		JWTRefreshSecret:    getEnv("JWT_REFRESH_SECRET", "super-secret-refresh-key"),
		JWTAccessTTLMinutes: getEnvAsInt("JWT_ACCESS_TTL_MINUTES", 60),
		JWTRefreshTTLHours:  getEnvAsInt("JWT_REFRESH_TTL_HOURS", 168),
		RedisURL:            getEnv("REDIS_URL", ""),
		AdminAllowlist:      getEnvAsList("ADMIN_ALLOWLIST"),
		SentryDSN:           getEnv("SENTRY_DSN", ""),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvAsInt(key string, fallback int) int {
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

func getEnvAsList(key string) []string {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
