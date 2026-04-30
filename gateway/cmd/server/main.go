package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/StradaOne/messenger/gateway/internal/auth"
	"github.com/StradaOne/messenger/gateway/internal/chat"
	"github.com/StradaOne/messenger/gateway/internal/user"
	"github.com/StradaOne/messenger/gateway/pkg/broker"
	"github.com/StradaOne/messenger/gateway/pkg/config"
	"github.com/StradaOne/messenger/gateway/pkg/database"
	"github.com/StradaOne/messenger/gateway/pkg/middleware"
	"github.com/StradaOne/messenger/gateway/pkg/proxy"
	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	rabbitMQConnectMaxAttempts = 15
	rabbitMQConnectRetryDelay  = 2 * time.Second
)

func main() {
	cfg := config.Load()
	logger := initLogger("debug") //TODO: env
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

	userRepo := user.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	memberRepo := chat.NewMemberRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)

	chatProducer := chat.NewProducer(ch)
	chatService := chat.NewService(chatRepo, memberRepo, chatProducer)
	memberService := chat.NewMemberService(memberRepo, chatRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	chatHandler := chat.NewHandler(chatService)
	memberHandler := chat.NewMemberHandler(memberService)
	messageProxy := proxy.NewServiceProxy(cfg.Services.MessageServiceURL)
	notificationProxy := proxy.NewServiceProxy(cfg.Services.NotificationServiceURL)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		userGroup := api.Group("/users")
		userGroup.Use(middleware.AuthMiddleware(authService))
		{
			userGroup.GET("/me", userHandler.GetMe)
			userGroup.PUT("/me", userHandler.UpdateProfile)
			userGroup.GET("/search", userHandler.Search)
		}

		chatsGroup := api.Group("/chats")
		chatsGroup.Use(middleware.AuthMiddleware(authService))
		{
			chatsGroup.POST("", chatHandler.Create)
			chatsGroup.GET("/user", chatHandler.SearchByUser)
			chatsGroup.GET("/:chat_id", chatHandler.GetByID)
			chatsGroup.GET("/name/:name", chatHandler.GetByName)
			chatsGroup.DELETE("/:chat_id", chatHandler.DeleteByID)
			chatsGroup.POST("/:chat_id/read", chatHandler.Read)

			chatsGroup.POST("/:chat_id/members", memberHandler.AddMember)
			chatsGroup.DELETE("/:chat_id/members/:user_id", memberHandler.DeleteMember)
			chatsGroup.POST("/:chat_id/leave", memberHandler.Leave)
			chatsGroup.POST("/:chat_id/members/:user_id/promote", memberHandler.Promote)
		}

		messagesGroup := api.Group("/messages")
		messagesGroup.Use(middleware.AuthMiddleware(authService))
		{
			messagesGroup.GET("/health", messageProxy)
			messagesGroup.POST("", messageProxy)
			messagesGroup.GET("/:chat_id", messageProxy)
			messagesGroup.DELETE("/:id", messageProxy)
			messagesGroup.PUT("/:id", messageProxy)
			messagesGroup.POST("/search", messageProxy)
		}

		{
			notificationsGroup := api.Group("/notifications")
			{
				notificationsGroup.GET("/health", notificationProxy)

			}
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
