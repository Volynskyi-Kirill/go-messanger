package config

import (
	"os"
)

type Config struct {
	Server ServerConfig
	Broker BrokerConfig
}

type ServerConfig struct {
	Port      string
	AppLogMod string
}

type BrokerConfig struct {
	URL string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      getEnv("PORT", "8080"),
			AppLogMod: getEnv("APP_LOG_MOD", "debug"),
		},
		Broker: BrokerConfig{
			URL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
