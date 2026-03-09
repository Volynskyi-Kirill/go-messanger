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
	"github.com/StradaOne/messenger/internal/user"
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

func setTestEnvData() {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_NAME", "messenger_test")
	os.Setenv("DB_SSLMODE", "disable")
	os.Setenv("DB_LOG_MODE", "silent")
	os.Setenv("JWT_SECRET", jwtSecret)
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

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWT.Secret, cfg.JWT.Expiry)

	chatRepo := chat.NewRepository(db)
	memberRepo := chat.NewMemberRepository(db)
	chatService := chat.NewService(chatRepo, memberRepo)

	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	chatHandler := chat.NewHandler(chatService)

	router := gin.Default()
	router.Use(middleware.CORSMiddleware())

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
			userGroup.GET("/search", userHandler.Search)
		}

		chatGroup := api.Group("/chats")
		chatGroup.Use(middleware.AuthMiddleware(authService))
		{
			chatGroup.POST("", chatHandler.Create)
			chatGroup.GET("/:chat_id", chatHandler.GetByID)
			chatGroup.DELETE("/:chat_id", chatHandler.DeleteByID)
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

		truncateAll(t, db)
		sqlDB, _ := db.DB()
		sqlDB.Close()
	})

	return baseURL, db
}
