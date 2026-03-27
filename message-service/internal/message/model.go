package message

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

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
	ReplyToID *uuid.UUID     `json:"reply_to_id"`
}

type Search struct {
	UserID uuid.UUID `json:"user_id"`
	Query  string    `json:"query"`
}
