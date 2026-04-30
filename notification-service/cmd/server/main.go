package main

import (
	"fmt"
	"log"
	"log/slog"
	"notification-service/internal/notification"
	"notification-service/pkg/broker"
	"notification-service/pkg/config"
	"notification-service/pkg/middleware"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	rabbitMQConnectMaxAttempts = 15
	rabbitMQConnectRetryDelay  = 2 * time.Second
)

func main() {
	cfg := config.Load()
	logger := initLogger(cfg.Server.AppLogMod)
	slog.SetDefault(logger)

	conn, ch, err := connectRabbitMQWithRetry(cfg.Broker.URL)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ",
			"err", err,
		)
		os.Exit(1)
	}
	defer conn.Close()
	defer ch.Close()

	notificationService := notification.NewService(conn, ch)
	notificationService.Start()

	notificationHandler := notification.NewHandler(notificationService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	api := router.Group("/api")

	{
		notificationsGroup := api.Group("/notifications")
		{
			notificationsGroup.GET("/health", notificationHandler.Health)

		}
	}

	log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	if err = router.Run(":" + cfg.Server.Port); err != nil {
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
