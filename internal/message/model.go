package message

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID     uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	ChatID uuid.UUID `json:"chat_id"`
	UserID uuid.UUID `json:"user_id"`
	// User      user.User `gorm:"foreignKey:UserID" json:"user,omitempty"` нужно ли?
	Content   string    `json:"content"`
	Edited    bool      `json:"edited"`
	Deleted   bool      `json:"deleted"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
