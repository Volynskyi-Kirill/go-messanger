package main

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

type User struct {
	ID           uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Chat struct {
	ID        uuid.UUID      `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	Type      ChatType       `json:"type"`
	Name      *string        `json:"name"`
	CreatorID uuid.UUID      `json:"creator_id"`
	Creator   *User          `json:"creator,omitempty"` // chat depends on user? and gets data from user...
	Members   []ChatMember   `gorm:"foreignKey:ChatID" json:"members,omitempty"`
	DeletedAt gorm.DeletedAt `json:"deleted_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type ChatRole string

const (
	ChatAdminRole  ChatRole = "admin"
	ChatMemberRole ChatRole = "member"
)

type ChatMember struct {
	ChatID      uuid.UUID `gorm:"primaryKey" json:"chat_id"`
	UserID      uuid.UUID `gorm:"primaryKey" json:"user_id"`
	User        User      `json:"user,omitempty"`
	Role        ChatRole  `json:"role"`
	UnreadCount int64     `json:"unread_count"`
	JoinedAt    time.Time `json:"joined_at"`
}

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
}
