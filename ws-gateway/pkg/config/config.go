package config

import (
	"os"
	"strings"

	"gorm.io/gorm/logger"
)

type Config struct {
	Server ServerConfig
}

type ServerConfig struct {
	Port      string
	AppLogMod string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      getEnv("PORT", "8080"),
			AppLogMod: getEnv("APP_LOG_MOD", "debug"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseLogMode(logModeStr string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(logModeStr)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Info
	}
}
