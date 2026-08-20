package config

import (
	"message-service/pkg/database"
	"os"
	"strconv"
	"strings"
	"time"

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
	MaxAttempts  int
	WriteTimeout time.Duration
	ReadTimeout  time.Duration
	BatchTimeout time.Duration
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
			MaxAttempts:  getEnvInt("KAFKA_MAX_ATTEMPTS", 10),
			WriteTimeout: getEnvDuration("KAFKA_WRITE_TIMEOUT", 10*time.Second),
			ReadTimeout:  getEnvDuration("KAFKA_READ_TIMEOUT", 10*time.Second),
			BatchTimeout: getEnvDuration("KAFKA_BATCH_TIMEOUT", 10*time.Millisecond),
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

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if durationValue, err := time.ParseDuration(value); err == nil {
			return durationValue
		}
	}
	return defaultValue
}
