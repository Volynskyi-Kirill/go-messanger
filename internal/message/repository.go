package message

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(m *Message) (*Message, error) {
	err := r.db.Create(m).Error
	return m, err
}

func (r *Repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Message{}, "id = ?", id).Error
}

func (r *Repository) GetByChatID(id uuid.UUID) ([]*Message, error) {
	var messages []*Message

	err := r.db.
		Where("chat_id = ?", id).
		Limit(20).
		Find(&messages).
		Error

	return messages, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Message, error) {
	var m Message
	err := r.db.First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("error finding message")
		}
		return nil, err
	}
	return &m, nil
}
