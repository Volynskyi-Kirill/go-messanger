package chat

import (
	"time"

	"github.com/StradaOne/messenger/internal/user"
	"github.com/google/uuid"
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

type Chat struct {
	ID           uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Type         ChatType          `gorm:"type:varchar(20);not null" json:"type"`
	Name         *string           `gorm:"type:varchar(255)" json:"name"`
	CreatorID    uuid.UUID         `gorm:"type:uuid;not null" json:"creator_id"`
	Creator      user.User         `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Participants []ChatParticipant `gorm:"foreignKey:ChatID" json:"participants,omitempty"`
	CreatedAt    time.Time         `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time         `gorm:"default:now()" json:"updated_at"`
}

type ChatParticipant struct {
	ChatID   uuid.UUID `gorm:"primaryKey;constraint:OnDelete:CASCADE;" json:"chat_id"`
	UserID   uuid.UUID `gorm:"primaryKey;index" json:"user_id"`
	User     user.User `json:"user,omitempty"`
	Role     ChatRole  `gorm:"type:varchar(255);not null;default:'member'" json:"role"`
	JoinedAt time.Time `gorm:"default:now()" json:"joined_at"`
}

func (Chat) TableName() string {
	return "chats"
}
