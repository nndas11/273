package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port            string
	ServiceABaseURL string
}

func Load() Config {
	return Config{
		Port:            envOrDefault("PORT", "5002"),
		ServiceABaseURL: envOrDefault("SERVICE_A_BASE_URL", "http://localhost:5001"),
	}
}

func (c Config) Addr() string { return ":" + c.Port }

func (c Config) BaseURL() string {
	return fmt.Sprintf("http://localhost:%s", c.Port)
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
