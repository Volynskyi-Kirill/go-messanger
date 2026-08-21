package main

import (
	"context"
	"log"
	"log/slog"
	"messenger/shared/kafka/events"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
	"ws-gateway/internal/session"
	"ws-gateway/pkg/config"
	pkafka "ws-gateway/pkg/kafka"

	"github.com/gin-gonic/gin"
	"github.com/olahol/melody"
)

func main() {
	cfg := config.Load()
	logger := initLogger(cfg.Server.AppLogMod)
	slog.SetDefault(logger)

	sessionManager := session.NewSessionManager()
	wsHandler := session.NewHandler(sessionManager)

	kafkaReader := pkafka.NewReader(cfg.Kafka.KafkaBrokers, events.MessageTopic, cfg.Kafka.GroupID)
	kafkaConsumer := session.NewKafkaConsumer(kafkaReader, sessionManager)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()

		kafkaConsumer.Start(ctx)
	}()

	m := melody.New()
	m.HandleConnect(wsHandler.HandleConnect)
	m.HandleDisconnect(wsHandler.HandleDisconnect)

	router := gin.New()

	router.GET("/ws", func(c *gin.Context) {
		m.HandleRequest(c.Writer, c.Request)
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status:": "ok",
		})
	})

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		log.Printf("🚀 Server starting on port %s\n", cfg.Server.Port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down ws-gateway...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown:", "err", err)
	}

	_ = m.Close()

	cancel()
	wg.Wait()

	if err := kafkaReader.Close(); err != nil {
		slog.Error("Error closing Kafka reader", "err", err)
	}

	slog.Info("ws-gateway gracefully stopped")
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
