package chat

import (
	"time"

	"github.com/StradaOne/messenger/internal/user"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChatType string
type ChatRole string

const (
	ChatDirect ChatType = "direct"
	ChatGroup  ChatType = "group"
)

const (
	ChatAdmin  ChatRole = "admin"
	ChatMember ChatRole = "member"
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

var (
	ErrNameRequired = &ValidationError{Message: "chat name is required for group chat"}
	ErrNameTooLong  = &ValidationError{Message: "chat name must be 255 characters or less"}
)

type Chat struct {
	ID           uuid.UUID         `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Type         ChatType          `json:"type"`
	Name         *string           `json:"name"`
	CreatorID    uuid.UUID         `json:"creator_id"`
	Creator      *user.User        `json:"creator,omitempty"`
	Participants []ChatParticipant `gorm:"foreignKey:ChatID" json:"participants,omitempty"`
	DeletedAt    gorm.DeletedAt    `json:"deleted_at"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type ChatParticipant struct {
	ChatID   uuid.UUID  `gorm:"primaryKey" json:"chat_id"`
	UserID   uuid.UUID  `gorm:"primaryKey" json:"user_id"`
	User     *user.User `json:"user,omitempty"`
	Role     ChatRole   `json:"role"`
	JoinedAt time.Time  `json:"joined_at"`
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
