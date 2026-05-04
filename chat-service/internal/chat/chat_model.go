package chat

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatType string

const (
	ChatDirect ChatType = "direct"
	ChatGroup  ChatType = "group"
)

var (
	ErrNameRequired                   = &ValidationError{Message: "chat name is required for group chat"}
	ErrNameTooLong                    = &ValidationError{Message: "chat name must be 255 characters or less"}
	ErrParticipantRequired            = &ValidationError{Message: "participant_id is required for direct chat"}
	ErrCannotCreateDirectChatWithSelf = &ValidationError{Message: "cannot create direct chat with yourself"}
)

type User struct {
	ID           uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Chat struct {
	ID          uuid.UUID      `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Type        ChatType       `json:"type"`
	Name        *string        `json:"name"`
	CreatorID   uuid.UUID      `json:"creator_id"`
	Creator     *User          `json:"creator,omitempty"` // chat depends on user? and gets data from user...
	Members     []ChatMember   `gorm:"foreignKey:ChatID" json:"members,omitempty"`
	UnreadCount int64          `gorm:"->;column:unread_count" json:"unread_count"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

func (c *Chat) Validate() error {
	if c.Type == ChatGroup && c.Name == nil {
		return ErrNameRequired
	}

	if c.Name != nil && len(*c.Name) > 255 {
		return ErrNameTooLong
	}

	return nil
}
