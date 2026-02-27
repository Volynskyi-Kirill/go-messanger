package chat

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrChatNotFound = errors.New("chat not found")
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(id uuid.UUID) (*Chat, error) {
	var c Chat
	err := r.db.Preload("Creator").First(&c, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrChatNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *Repository) FindByName(name string) ([]*Chat, error) {
	var chats []*Chat

	err := r.db.Where("name ILIKE ?", fmt.Sprintf("%%%s%%", name)).Find(&chats).Error
	return chats, err
}

func (r *Repository) FindByUser(id uuid.UUID) ([]*Chat, error) {
	var chats []*Chat
	err := r.db.
		Joins("JOIN chat_participants ON chats.id = chat_participants.chat_id").
		Where("chat_participants.user_id = ?", id).
		Find(&chats).Error
	return chats, err
}

func (r *Repository) Create(c *Chat) (*Chat, error) {
	err := r.db.Create(c).Error
	return c, err
}

func (r *Repository) DeleteByID(id uuid.UUID) error {
	return r.db.Delete(&Chat{}, id).Error
}
