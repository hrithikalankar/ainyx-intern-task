package configs

import (
	"os"
)

type Config struct {
	DBPath     string
	ServerPort string
}

func LoadConfig() *Config {
	return &Config{
		DBPath:     getEnv("DB_PATH", "./users.db"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}