package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv                string
	HTTPPort              string
	DBURL                 string
	RedisURL              string
	CacheTTL              time.Duration
	JWTSecret             string
	AccessTokenDuration   time.Duration
	RefreshTokenDuration  time.Duration
	PasswordResetDuration time.Duration
	RefreshCookieSecure   bool
	RefreshCookieDomain   string
	RefreshCookieSameSite string
}

func Load() Config {
	return Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		HTTPPort:              getEnv("HTTP_PORT", "8080"),
		DBURL:                 getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/backend_hunting?sslmode=disable"),
		RedisURL:              getEnv("REDIS_URL", ""),
		CacheTTL:              getDurationEnv("CACHE_TTL", 3*time.Hour),
		JWTSecret:             getEnv("JWT_SECRET", "change-me"),
		AccessTokenDuration:   getDurationEnv("ACCESS_TOKEN_DURATION", time.Minute*15),
		RefreshTokenDuration:  getDurationEnv("REFRESH_TOKEN_DURATION", time.Hour*24*7),
		PasswordResetDuration: getDurationEnv("PASSWORD_RESET_DURATION", time.Minute*30),
		RefreshCookieSecure:   getBoolEnv("REFRESH_COOKIE_SECURE", false),
		RefreshCookieDomain:   getEnv("REFRESH_COOKIE_DOMAIN", ""),
		RefreshCookieSameSite: getEnv("REFRESH_COOKIE_SAMESITE", "Lax"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return d
}

func getBoolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return b
}
