package main

import (
	"log"

	"github.com/StradaOne/messenger/internal/auth"
	"github.com/StradaOne/messenger/internal/message"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/config"
	"github.com/StradaOne/messenger/pkg/database"
	"github.com/StradaOne/messenger/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// TODO: need DI
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	userRepo := user.NewRepository(db)
	messageRepo := message.NewRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)
	messageService := message.NewService(messageRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	messageHandler := message.NewHandler(messageService)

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
	}

	log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
