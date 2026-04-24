package main

import (
	"fmt"
	"log"
	"log/slog"
	"message-service/internal/message"
	"message-service/pkg/broker"
	"message-service/pkg/config"
	"message-service/pkg/database"
	pkafka "message-service/pkg/kafka"
	"message-service/pkg/middleware"
	"messenger/shared/kafka/events"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	rabbitMQConnectMaxAttempts = 15
	rabbitMQConnectRetryDelay  = 2 * time.Second
	httpClientTimeout          = 5 * time.Second
)

func main() {
	cfg := config.Load()
	logger := initLogger(cfg.Server.AppLogMod)
	slog.SetDefault(logger)

	// TODO: need DI
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	conn, ch, err := connectRabbitMQWithRetry(cfg.Broker.URL)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ",
			"err", err,
		)
		os.Exit(1)
	}
	defer conn.Close()
	defer ch.Close()

	kafkaWriter := pkafka.NewWriter(cfg.Kafka.KafkaBrokers, events.MessageTopic)
	defer kafkaWriter.Close()
	kafkaProducer := message.NewKafkaProducer(kafkaWriter)

	producer := message.NewProducer(ch)
	messageRepo := message.NewRepository(db)
	httpClient := &http.Client{Timeout: httpClientTimeout}
	chatClient := message.NewChatHTTPClient(cfg.Services.ChatServiceURL, httpClient)
	messageService := message.NewService(messageRepo, *producer, chatClient, kafkaProducer)
	messageHandler := message.NewHandler(messageService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	api := router.Group("/api")

	api.GET("/health", messageHandler.Health)
	{
		messagesGroup := api.Group("/messages")
		messagesGroup.Use(middleware.AuthMiddleware())
		{
			messagesGroup.GET("/health", messageHandler.Health)
			messagesGroup.POST("", messageHandler.Create)
			messagesGroup.GET("/:chat_id", messageHandler.GetByChatID)
			messagesGroup.DELETE("/:id", messageHandler.Delete)
			messagesGroup.PUT("/:id", messageHandler.Update)
			messagesGroup.POST("/search", messageHandler.Search)
		}
	}

	log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func connectRabbitMQWithRetry(url string) (*amqp.Connection, *amqp.Channel, error) {
	var lastErr error

	for attemptIndex := range rabbitMQConnectMaxAttempts {
		attempt := attemptIndex + 1
		conn, ch, err := broker.Connect(url)
		if err == nil {
			return conn, ch, nil
		}

		lastErr = err
		slog.Warn("RabbitMQ is not ready",
			"attempt", attempt,
			"max_attempts", rabbitMQConnectMaxAttempts,
			"retry_after", rabbitMQConnectRetryDelay.String(),
			"err", err,
		)

		if attempt < rabbitMQConnectMaxAttempts {
			time.Sleep(rabbitMQConnectRetryDelay)
		}
	}

	return nil, nil, fmt.Errorf("failed to connect to RabbitMQ after %d attempts: %w", rabbitMQConnectMaxAttempts, lastErr)
}

func initLogger(level string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: getLogLevel(level),
	}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)
	return logger
}

func getLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
