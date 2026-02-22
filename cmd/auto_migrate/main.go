package main

import (
	"log"

	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/message"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/config"
	"github.com/StradaOne/messenger/pkg/database"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = db.AutoMigrate(
		&user.User{},
		&chat.Chat{},
		&chat.ChatParticipant{},
		&message.Message{},
	)

	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Migration completed successfully!")
}
