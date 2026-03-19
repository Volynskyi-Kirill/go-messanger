package main

import (
	"log"
	"time"

	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/user"
	"github.com/StradaOne/messenger/pkg/config"
	"github.com/StradaOne/messenger/pkg/database"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrDatabaseConnection = "failed to connect to database"
	ErrUserCreation       = "failed to create user"
	ErrChatCreation       = "failed to create chat"
	ErrMemberCreation     = "failed to create chat member"
	ErrMessageCreation    = "failed to create message"
)

func main() {
	log.Println("🚀 Starting database population...")

	cfg := config.Load()

	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal(ErrDatabaseConnection, ": ", err)
	}

	if err := populateDatabase(db); err != nil {
		log.Fatal("Failed to populate database: ", err)
	}

	log.Println("✅ Database populated successfully!")
}

func populateDatabase(db *gorm.DB) error {
	users, err := createUsers(db)
	if err != nil {
		return err
	}
	log.Printf("✅ Created %d users\n", len(users))

	directChat, err := createDirectChat(db, users[0], users[1])
	if err != nil {
		return err
	}
	log.Println("✅ Created direct chat")

	groupChat, err := createGroupChat(db, users[0], users)
	if err != nil {
		return err
	}
	log.Println("✅ Created group chat")

	if err := createMessages(db, directChat.ID, []uuid.UUID{users[0].ID, users[1].ID}); err != nil {
		return err
	}
	log.Println("✅ Created messages in direct chat")

	if err := createMessages(db, groupChat.ID, []uuid.UUID{users[0].ID, users[1].ID, users[2].ID}); err != nil {
		return err
	}
	log.Println("✅ Created messages in group chat")

	return nil
}

func createUsers(db *gorm.DB) ([]user.User, error) {
	usersData := []struct {
		email    string
		name     string
		password string
	}{
		{"alice@example.com", "Alice Johnson", "password123"},
		{"bob@example.com", "Bob Smith", "password123"},
		{"charlie@example.com", "Charlie Brown", "password123"},
	}

	var users []user.User

	for _, userData := range usersData {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userData.password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}

		u := user.User{
			Email:        userData.email,
			Name:         userData.name,
			PasswordHash: string(hashedPassword),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := db.Create(&u).Error; err != nil {
			return nil, err
		}

		users = append(users, u)
		log.Printf("  - Created user: %s (%s)\n", u.Name, u.Email)
	}

	return users, nil
}

func createDirectChat(db *gorm.DB, creator, participant user.User) (*chat.Chat, error) {
	c := chat.Chat{
		Type:      chat.ChatDirect,
		CreatorID: creator.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := db.Create(&c).Error; err != nil {
		return nil, err
	}

	members := []chat.ChatMember{
		{
			ChatID:   c.ID,
			UserID:   creator.ID,
			Role:     chat.ChatMemberRole,
			JoinedAt: time.Now(),
		},
		{
			ChatID:   c.ID,
			UserID:   participant.ID,
			Role:     chat.ChatMemberRole,
			JoinedAt: time.Now(),
		},
	}

	for _, m := range members {
		if err := db.Create(&m).Error; err != nil {
			return nil, err
		}
	}

	log.Printf("  - Direct chat between %s and %s\n", creator.Name, participant.Name)

	return &c, nil
}

func createGroupChat(db *gorm.DB, creator user.User, participants []user.User) (*chat.Chat, error) {
	chatName := "Team Discussion"

	c := chat.Chat{
		Type:      chat.ChatGroup,
		Name:      &chatName,
		CreatorID: creator.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := db.Create(&c).Error; err != nil {
		return nil, err
	}

	creatorMember := chat.ChatMember{
		ChatID:   c.ID,
		UserID:   creator.ID,
		Role:     chat.ChatAdminRole,
		JoinedAt: time.Now(),
	}

	if err := db.Create(&creatorMember).Error; err != nil {
		return nil, err
	}

	for _, participant := range participants {
		if participant.ID == creator.ID {
			continue
		}

		m := chat.ChatMember{
			ChatID:   c.ID,
			UserID:   participant.ID,
			Role:     chat.ChatMemberRole,
			JoinedAt: time.Now(),
		}

		if err := db.Create(&m).Error; err != nil {
			return nil, err
		}
	}

	log.Printf("  - Group chat: %s with %d members\n", chatName, len(participants))

	return &c, nil
}

type Message struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()"  json:"id"`
	ChatID    uuid.UUID      `json:"chat_id"`
	UserID    uuid.UUID      `json:"user_id"`
	Text      string         `json:"text"`
	IsRead    bool           `json:"is_read"`
	Edited    bool           `json:"edited"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func createMessages(db *gorm.DB, chatID uuid.UUID, userIDs []uuid.UUID) error {
	messagesData := []struct {
		text   string
		userID uuid.UUID
	}{
		{"Hello everyone! 👋", userIDs[0]},
		{"Hi there! How are you?", userIDs[1]},
	}

	if len(userIDs) > 2 {
		messagesData = append(messagesData, struct {
			text   string
			userID uuid.UUID
		}{"Great to be here!", userIDs[2]})
	}

	for _, msgData := range messagesData {
		msg := Message{
			ChatID:    chatID,
			UserID:    msgData.userID,
			Text:      msgData.text,
			Edited:    false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := db.Create(&msg).Error; err != nil {
			return err
		}
	}

	return nil
}
