package e2e

import (
	"testing"
	"time"

	"github.com/StradaOne/messenger/internal/user"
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

func CreateTestUsers(t *testing.T, db *gorm.DB) []user.User {
	t.Helper()

	users := []user.User{
		{
			Email:        "alice@example.com",
			Name:         "Alice Johnson",
			PasswordHash: "hash1",
		},
		{
			Email:        "bob@example.com",
			Name:         "Bob Smith",
			PasswordHash: "hash2",
		},
		{
			Email:        "alicia@example.com",
			Name:         "Alicia Brown",
			PasswordHash: "hash4",
		},
	}

	for i := range users {
		err := db.Create(&users[i]).Error
		if err != nil {
			t.Fatalf("Failed to create test user: %v", err)
		}
	}

	return users
}
