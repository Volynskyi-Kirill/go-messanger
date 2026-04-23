package config

import (
	"message-service/pkg/database"
	"os"
	"strings"

	"gorm.io/gorm/logger"
)

type Config struct {
	Server   ServerConfig
	Database database.Config
	Broker   BrokerConfig
	Kafka    KafkaConfig
	Services Services
}

type ServerConfig struct {
	Port      string
	AppLogMod string
}

type BrokerConfig struct {
	URL string
}

type KafkaConfig struct {
	KafkaBrokers []string
	KafkaTopic   string
}

type Services struct {
	ChatServiceURL string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      getEnv("PORT", "8080"),
			AppLogMod: getEnv("APP_LOG_MOD", "debug"),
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
		Broker: BrokerConfig{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
		Services: Services{
			ChatServiceURL: getEnv("CHAT_SERVICE_URL", "http://chat-service:8080"),
		},
		Kafka: KafkaConfig{
			KafkaBrokers: getKafkaBrokers("KAFKA_BROKERS", "kafka:9092"),
			KafkaTopic:   getEnv("KAFKA_TOPIC", "messages"),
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

func getKafkaBrokers(key, defaultValue string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}

	return []string{defaultValue}
}
