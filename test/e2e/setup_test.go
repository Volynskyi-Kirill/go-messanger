package e2e

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/StradaOne/messenger/internal/auth"
	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/message"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/broker"
	"github.com/StradaOne/messenger/pkg/config"
	"github.com/StradaOne/messenger/pkg/database"
	"github.com/StradaOne/messenger/pkg/middleware"
	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
	"gorm.io/gorm"
)

func truncateAll(t *testing.T, db *gorm.DB) {
	t.Helper()
	tables := []string{"chat_members", "chats", "users"}
	for _, table := range tables {
		err := db.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)).Error
		if err != nil {
			t.Fatalf("Failed to truncate table %s: %v", table, err)
		}
	}
}

const jwtSecret = "test_secret_key"

const (
	brokerConnectMaxAttempts = 30
	brokerConnectRetryDelay  = 1 * time.Second
)

func setTestEnvData() {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_NAME", "messenger_test")
	os.Setenv("DB_SSLMODE", "disable")
	os.Setenv("DB_LOG_MODE", "silent")
	os.Setenv("JWT_SECRET", jwtSecret)
	os.Setenv("RABBITMQ_URL", "amqp://guest:guest@localhost:5673/")
}

func setupTestServer(t *testing.T) (string, *gorm.DB) {
	t.Helper()
	setTestEnvData()

	cfg := config.Load()
	gin.SetMode(gin.TestMode)

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	truncateAll(t, db)

	//TODO: add start notification service from task-b
	conn, ch, err := broker.Connect(cfg.Broker.URL)
	for attempt := 1; err != nil && attempt < brokerConnectMaxAttempts; attempt++ {
		time.Sleep(brokerConnectRetryDelay)
		conn, ch, err = broker.Connect(cfg.Broker.URL)
	}
	if err != nil {
		t.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	userRepo := user.NewRepository(db)
	messageRepo := message.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	memberRepo := chat.NewMemberRepository(db)

	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)
	producer := message.NewProducer(ch)
	messageService := message.NewService(messageRepo, *producer, memberRepo)
	chatService := chat.NewService(chatRepo, memberRepo)
	memberService := chat.NewMemberService(memberRepo, chatRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	messageHandler := message.NewHandler(messageService)
	chatHandler := chat.NewHandler(chatService)
	memberHandler := chat.NewMemberHandler(memberService)

	router := gin.New()
	router.Use(gin.Recovery())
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

		chatsGroup := api.Group("/chats")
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

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	baseURL := fmt.Sprintf("http://%s/api", listener.Addr().String())

	srv := &http.Server{
		Handler: router,
	}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Listen error: %s\n", err)
		}
	}()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)

		ch.Close()
		conn.Close()

		truncateAll(t, db)
		sqlDB, _ := db.DB()
		sqlDB.Close()
	})

	return baseURL, db
}
