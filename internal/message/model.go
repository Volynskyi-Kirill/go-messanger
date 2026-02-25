package message

import (
	"time"

	"github.com/StradaOne/messenger/internal/user"
	"github.com/google/uuid"
)

type Message struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ChatID    uuid.UUID `gorm:"type:uuid;not null;constraint:OnDelete:CASCADE;index:idx_messages_chat_created,priority:1" json:"chat_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;constraint:OnDelete:CASCADE;index" json:"user_id"`
	User      user.User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Text      string    `gorm:"type:text;not null" json:"text"`
	IsEdited  bool      `gorm:"bool;default:false" json:"is_edited"`
	IsDeleted bool      `gorm:"bool;default:false" json:"is_deleted"`
	CreatedAt time.Time `gorm:"index:idx_messages_chat_created,priority:2,sort:desc;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`
}

