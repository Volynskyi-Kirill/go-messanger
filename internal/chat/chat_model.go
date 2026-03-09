package chat

import (
	"time"

	"github.com/StradaOne/messenger/internal/user"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatType string

const (
	ChatDirect ChatType = "direct"
	ChatGroup  ChatType = "group"
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

var (
	ErrNameRequired                   = &ValidationError{Message: "chat name is required for group chat"}
	ErrNameTooLong                    = &ValidationError{Message: "chat name must be 255 characters or less"}
	ErrParticipantRequired            = &ValidationError{Message: "participant_id is required for direct chat"}
	ErrCannotCreateDirectChatWithSelf = &ValidationError{Message: "cannot create direct chat with yourself"}
)

type Chat struct {
	ID        uuid.UUID      `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Type      ChatType       `json:"type"`
	Name      *string        `json:"name"`
	CreatorID uuid.UUID      `json:"creator_id"`
	Creator   *user.User     `json:"creator,omitempty"`
	Members   []ChatMember   `gorm:"foreignKey:ChatID" json:"members,omitempty"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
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
