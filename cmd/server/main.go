package main

import (
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/StradaOne/messenger/internal/auth"
	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/message"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/broker"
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

	//TODO: add start notification service from task-b
	conn, ch, err := broker.Connect(cfg.Broker.URL)
	if err != nil {
		slog.Error("Failed to connect to RabbitMQ",
			"err", err,
		)
		os.Exit(1)
	}
	defer conn.Close()
	defer ch.Close()

	userRepo := user.NewRepository(db)
	messageRepo := message.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	memberRepo := chat.NewMemberRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)
	producer := message.NewProducer(ch)
	messageService := message.NewService(messageRepo, *producer, memberRepo, chatRepo)
	chatService := chat.NewService(chatRepo, memberRepo)
	memberService := chat.NewMemberService(memberRepo, chatRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	messageHandler := message.NewHandler(messageService)
	chatHandler := chat.NewHandler(chatService)
	memberHandler := chat.NewMemberHandler(memberService)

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

		chatsGroup := api.Group("/chat")
		chatsGroup.Use(middleware.AuthMiddleware(authService))
		{
			chatsGroup.POST("", chatHandler.Create)
			chatsGroup.GET("/user", chatHandler.SearchByUser)
			chatsGroup.GET("/:chat_id", chatHandler.GetByID)
			chatsGroup.GET("/name/:name", chatHandler.GetByName)
			chatsGroup.DELETE("/:chat_id", chatHandler.DeleteByID)

			chatsGroup.POST("/:chat_id/members", memberHandler.AddMember)
			chatsGroup.DELETE("/:chat_id/members/:user_id", memberHandler.DeleteMember)
			chatsGroup.POST("/:chat_id/leave", memberHandler.Leave)
			chatsGroup.POST("/:chat_id/members/:user_id/promote", memberHandler.Promote)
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
