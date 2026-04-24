package main

import (
	"chat-service/internal/chat"
	"chat-service/pkg/broker"
	"chat-service/pkg/config"
	"chat-service/pkg/database"
	"chat-service/pkg/middleware"
	"fmt"
	"log"
	"log/slog"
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
	defer func(conn *amqp.Connection) {
		err := conn.Close()
		if err != nil {
			//todo
		}
	}(conn)
	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {
			//todo
		}
	}(ch)

	chatRepo := chat.NewRepository(db)
	memberRepo := chat.NewMemberRepository(db)

	chatProducer := chat.NewProducer(ch)
	memberService := chat.NewMemberService(memberRepo, chatRepo)
	chatService := chat.NewService(chatRepo, memberRepo, chatProducer, *memberService)
	chatHandler := chat.NewHandler(chatService)

	memberConsumer := chat.NewMemberConsumer(memberRepo, ch)
	memberConsumer.ListenChannel()

	memberHandler := chat.NewMemberHandler(memberService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	api := router.Group("/api")
	{
		api.GET("/health", chatHandler.Health)

		chatsGroup := api.Group("/chats")
		chatsGroup.Use(middleware.AuthMiddleware())
		{
			chatsGroup.GET("/health", chatHandler.Health)
			chatsGroup.POST("", chatHandler.Create)
			chatsGroup.GET("/user", chatHandler.SearchByUser)
			chatsGroup.GET("/:chat_id", chatHandler.GetByID)
			chatsGroup.GET("/name/:name", chatHandler.GetByName)
			chatsGroup.DELETE("/:chat_id", chatHandler.DeleteByID)
			chatsGroup.POST("/:chat_id/read", chatHandler.Read)

			chatsGroup.GET("/:chat_id/members", memberHandler.GetChatMembers)
			chatsGroup.POST("/:chat_id/members", memberHandler.AddMember)
			chatsGroup.DELETE("/:chat_id/members/:user_id", memberHandler.DeleteMember)
			chatsGroup.GET("/:chat_id/members/:user_id/exists", memberHandler.IsMember)
			chatsGroup.POST("/:chat_id/leave", memberHandler.Leave)
			chatsGroup.POST("/:chat_id/members/:user_id/promote", memberHandler.Promote)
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
