package config

import (
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"os"
)

// Config holds application configuration
type Config struct {
	DatabaseURL string
	Port        string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Load .env file if it exists (don't fail if it doesn't)
	_ = godotenv.Load()

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://irrigation:password@localhost:5432/irrigation_db?sslmode=disable"),
		Port:        getEnv("PORT", "8080"),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	logrus.Warnf("Environment variable %s not set, using default: %s", key, defaultVal)
	return defaultVal
}
