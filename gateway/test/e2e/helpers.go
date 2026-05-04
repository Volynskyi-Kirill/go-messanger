package e2e

import (
	"testing"
	"time"

	"github.com/StradaOne/messenger/gateway/internal/user"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func CreateJWTToken(t *testing.T, userID uuid.UUID, secret string) string {
	t.Helper()

	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenObj.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	return token
}

func NewTestUser(email, name, passwordHash string) user.User {
	return user.User{
		Email:        email,
		Name:         name,
		PasswordHash: passwordHash,
	}
}

func CreateTestUsers(t *testing.T, db *gorm.DB) []user.User {
	t.Helper()

	users := []user.User{
		NewTestUser("alice@example.com", "Alice Johnson", "hash1"),
		NewTestUser("bob@example.com", "Bob Smith", "hash2"),
		NewTestUser("alicia@example.com", "Alicia Brown", "hash4"),
	}

	for i := range users {
		err := db.Create(&users[i]).Error
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
	}

	return users
}

//func CreateTestChat(t *testing.T, db *gorm.DB, name string, chatType chat.ChatType, creatorID uuid.UUID) chat.Chat {
//	t.Helper()
//
//	c := chat.Chat{
//		Type:      chatType,
//		Name:      &name,
//		CreatorID: creatorID,
//	}
//
//	err := db.Create(&c).Error
//	if err != nil {
//		t.Fatalf("Failed to create test chat: %v", err)
//	}
//
//	return c
//}

//func NewTestChatMember(chatID, userID uuid.UUID, role chat.ChatRole) chat.ChatMember {
//	return chat.ChatMember{
//		ChatID: chatID,
//		UserID: userID,
//		Role:   role,
//	}
//}

//func CreateTestChatMembers(t *testing.T, db *gorm.DB, members ...chat.ChatMember) []chat.ChatMember {
//	t.Helper()
//
//	for i := range members {
//		err := db.Create(&members[i]).Error
//		if err != nil {
//			t.Fatalf("Failed to create test chat member: %v", err)
//		}
//	}
//
//	return members
//}
