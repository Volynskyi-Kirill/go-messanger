package main

import (
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/StradaOne/messenger/internal/auth"
	"github.com/StradaOne/messenger/internal/message"
	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/config"
	"github.com/StradaOne/messenger/pkg/database"
	"github.com/StradaOne/messenger/pkg/middleware"
	"github.com/gin-gonic/gin"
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
	messageRepo := message.NewRepository(db)
	chatRepo := chat.NewRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)
	messageService := message.NewService(messageRepo)
	chatService := chat.NewService(chatRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	messageHandler := message.NewHandler(messageService)
	chatHandler := chat.NewHandler(chatService)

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

		messagesGroup := api.Group("/message")
		messagesGroup.Use(middleware.AuthMiddleware(authService))
		{
			messagesGroup.POST("", messageHandler.Create)
			messagesGroup.GET("/:chat_id", messageHandler.GetByChatID)
			messagesGroup.DELETE("/:id", messageHandler.Delete)
		}

		chatGroup := api.Group("/chat")
		chatGroup.Use(middleware.AuthMiddleware(authService))
		{
			chatGroup.POST("", chatHandler.Create)
			chatGroup.GET("/user", chatHandler.GetByUser)
			chatGroup.GET("/:id", chatHandler.GetByID)
			chatGroup.GET("/name/:name", chatHandler.GetByName)
			chatGroup.DELETE("/:id", chatHandler.DeleteByID)
		}
	}

	log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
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
