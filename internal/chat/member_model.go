package chat

import (
	"time"

	"github.com/StradaOne/messenger/internal/user"
	"github.com/google/uuid"
)

type ChatRole string

const (
	ChatAdminRole  ChatRole = "admin"
	ChatMemberRole ChatRole = "member"
)

type ChatMember struct {
	ChatID   uuid.UUID  `gorm:"primaryKey" json:"chat_id"`
	UserID   uuid.UUID  `gorm:"primaryKey" json:"user_id"`
	User     *user.User `json:"user,omitempty"`
	Role     ChatRole   `json:"role"`
	JoinedAt time.Time  `json:"joined_at"`
}
