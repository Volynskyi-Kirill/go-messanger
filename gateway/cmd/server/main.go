package main

import (
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/StradaOne/messenger/gateway/internal/auth"
	"github.com/StradaOne/messenger/gateway/internal/user"
	"github.com/StradaOne/messenger/gateway/pkg/config"
	"github.com/StradaOne/messenger/gateway/pkg/database"
	"github.com/StradaOne/messenger/gateway/pkg/middleware"
	"github.com/StradaOne/messenger/gateway/pkg/proxy"
	"github.com/gin-gonic/gin"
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

	userRepo := user.NewRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)

	messageProxy, err := proxy.NewServiceProxy(cfg.Services.MessageServiceURL)
	if err != nil {
		log.Fatal("Failed to create proxy service:", err)
	}
	notificationProxy, err := proxy.NewServiceProxy(cfg.Services.NotificationServiceURL)
	if err != nil {
		log.Fatal("Failed to create proxy service:", err)
	}
	chatProxy, err := proxy.NewServiceProxy(cfg.Services.ChatServiceURL)
	if err != nil {
		log.Fatal("Failed to create proxy service:", err)
	}
	wsProxy, err := proxy.NewWebSocketProxy(cfg.WebSocketConfig.URL)
	if err != nil {
		log.Fatal("Failed to create proxy service:", err)
	}

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/ws", middleware.AuthMiddleware(authService), func(c *gin.Context) {
		// TODO: подробнее узнать зачем вот так сделано
		userID := c.GetInt64("user_id")

		c.Request.Header.Set("X-User-ID", strconv.FormatInt(userID, 10))

		wsProxy.ServeHTTP(c.Writer, c.Request)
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

		messagesGroup := api.Group("/messages")
		messagesGroup.Use(middleware.AuthMiddleware(authService))
		{
			messagesGroup.GET("/health", gin.WrapH(messageProxy))
			messagesGroup.POST("", gin.WrapH(messageProxy))
			messagesGroup.GET("/:chat_id", gin.WrapH(messageProxy))
			messagesGroup.DELETE("/:id", gin.WrapH(messageProxy))
			messagesGroup.PUT("/:id", gin.WrapH(messageProxy))
			messagesGroup.POST("/search", gin.WrapH(messageProxy))
		}

		{
			notificationsGroup := api.Group("/notifications")
			{
				notificationsGroup.GET("/health", gin.WrapH(notificationProxy))

			}
		}

		chatsGroup := api.Group("/chats")
		chatsGroup.Use(middleware.AuthMiddleware(authService))
		{
			chatsGroup.GET("/health", gin.WrapH(chatProxy))
			chatsGroup.POST("", gin.WrapH(chatProxy))
			chatsGroup.GET("/user", gin.WrapH(chatProxy))
			chatsGroup.GET("/:chat_id", gin.WrapH(chatProxy))
			chatsGroup.GET("/name/:name", gin.WrapH(chatProxy))
			chatsGroup.DELETE("/:chat_id", gin.WrapH(chatProxy))
			chatsGroup.POST("/:chat_id/read", gin.WrapH(chatProxy))

			chatsGroup.POST("/:chat_id/members", gin.WrapH(chatProxy))
			chatsGroup.DELETE("/:chat_id/members/:user_id", gin.WrapH(chatProxy))
			chatsGroup.POST("/:chat_id/leave", gin.WrapH(chatProxy))
			chatsGroup.POST("/:chat_id/members/:user_id/promote", gin.WrapH(chatProxy))
		}
	}

	log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	if err = router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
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
