package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"ws-gateway/pkg/config"
	"ws-gateway/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/olahol/melody"
)

func main() {
	cfg := config.Load()
	logger := initLogger(cfg.Server.AppLogMod)
	slog.SetDefault(logger)

	m := melody.New()

	m.HandleConnect(func(s *melody.Session) {
		//todo: move to handlares file (use auth as a function)
		// id, _ := c.Get("user_id")
		// id, _ :=
	})

	m.HandleDisconnect(func(s *melody.Session) {
		log.Println("session closed")
	})

	router := gin.New()

	router.GET("/ws", middleware.AuthMiddleware(), func(c *gin.Context) {
		m.HandleRequest(c.Writer, c.Request)
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status:": "ok",
		})
	})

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
