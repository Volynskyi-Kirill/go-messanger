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

func (r *Repository) Ping() error {
	return r.db.Raw("SELECT 1").Error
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

func (r *Repository) FindByUser(userID uuid.UUID, query string) ([]*Chat, error) {
	var chats []*Chat
	searchTerm := "%" + query + "%"

	err := r.db.
		Model(&Chat{}).
		Select("chats.*, my_membership.unread_count as unread_count").
		Joins("JOIN chat_members AS my_membership ON my_membership.chat_id = chats.id").
		Where("my_membership.user_id = ?", userID).
		Joins("LEFT JOIN chat_members AS other_member ON other_member.chat_id = chats.id AND other_member.user_id != ?", userID).
		Joins("LEFT JOIN users AS interlocutor ON interlocutor.id = other_member.user_id").
		Where(
			r.db.Where("chats.type = ? AND chats.name ILIKE ?", ChatGroup, searchTerm).
				Or("chats.type = ? AND interlocutor.name ILIKE ?", ChatDirect, searchTerm),
		).
		Group("chats.id, my_membership.unread_count").
		Order("chats.updated_at DESC").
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
