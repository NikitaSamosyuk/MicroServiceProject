package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr      string
	DBPath    string
	APIKey    string
	RateLimit int
}

func Load() Config {
	return Config{
		Addr:      getEnv("ADDR", ":8000"),
		DBPath:    getEnv("DB_PATH", "tv.db"),
		APIKey:    getEnv("API_KEY", "dev-secret-key-change-me"),
		RateLimit: getEnvInt("RATE_LIMIT", 120),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
