package config

import (
	"os"
)

type Config struct {
	// Server settings
	Port           string
	AllowedNetwork string // e.g., "192.168.1.0/24"

	// OpenRouter settings
	OpenRouterAPIKey string
	OpenRouterURL    string

	// Storage settings
	DataDir string
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8080"),
		AllowedNetwork:   getEnv("ALLOWED_NETWORK", "192.168.1.0/24"),
		OpenRouterAPIKey: getEnv("OPENROUTER_API_KEY", ""),
		OpenRouterURL:    getEnv("OPENROUTER_URL", "https://openrouter.ai/api/v1"),
		DataDir:          getEnv("DATA_DIR", "./data"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
