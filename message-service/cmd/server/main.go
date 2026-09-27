package main

import (
	"context"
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
	"os/signal"
	"strings"
	"syscall"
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
	sqlDB, _ := db.DB()

	conn, ch, err := connectRabbitMQWithRetry(cfg.Broker.URL)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ",
			"err", err,
		)
		os.Exit(1)
	}

	kafkaWriter := pkafka.NewWriter(cfg.Kafka, events.MessageTopic)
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

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down message-service...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown:", "err", err)
	}

	if err := kafkaWriter.Close(); err != nil {
		slog.Error("Error closing Kafka writer", "err", err)
	}
	ch.Close()
	conn.Close()
	slog.Info("Server exiting")
	if sqlDB != nil {
		sqlDB.Close()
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
