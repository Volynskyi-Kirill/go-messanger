package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/StradaOne/messenger/gateway/pkg/database"
	"gorm.io/gorm/logger"
)

type Config struct {
	Server          ServerConfig
	Database        database.Config
	JWT             JWTConfig
	Broker          BrokerConfig
	Services        Services
	WebSocketConfig WebSocketConfig
}

type ServerConfig struct {
	Port string
}

type JWTConfig struct {
	Secret string
	Expiry time.Duration
}

type BrokerConfig struct {
	URL string
}

type Services struct {
	MessageServiceURL      string
	NotificationServiceURL string
	ChatServiceURL         string
}

type WebSocketConfig struct {
	URL string
}

func Load() *Config {
	jwtExpiry, err := time.ParseDuration(getEnv("JWT_EXPIRY", "24h"))
	if err != nil {
		log.Fatal("Invalid JWT_EXPIRY format")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Database: database.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "messenger"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			LogMode:  parseLogMode(getEnv("DB_LOG_MODE", "info")),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key-change-this"),
			Expiry: jwtExpiry,
		},
		Broker: BrokerConfig{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
		Services: Services{
			MessageServiceURL:      getEnv("MESSAGE_SERVICE_URL", "http://localhost:8080"),
			NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8080"),
			ChatServiceURL:         getEnv("CHAT_SERVICE_URL", "http://chat-service:8080"),
		},
		WebSocketConfig: WebSocketConfig{
			URL: getEnv("WS_GATEWAY_URL", "http://ws-gateway:8080"),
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
