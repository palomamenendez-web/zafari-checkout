package config

import (
	"os"
	"time"
)

type Config struct {
	Port          string
	FXApiURL      string
	CacheTTL      time.Duration
	DefaultMarkup string
	SessionTTL    time.Duration
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		FXApiURL:      getEnv("FX_API_URL", "https://open.er-api.com/v6/latest/USD"),
		CacheTTL:      10 * time.Minute,
		DefaultMarkup: getEnv("DEFAULT_MARKUP", "2.5"),
		SessionTTL:    15 * time.Minute,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
