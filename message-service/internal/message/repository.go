package message

import (
	"errors"
	"time"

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

func (r *Repository) Update(m *Message) (*Message, error) {
	var msg *Message

	err := r.db.First(&msg, "id = ?", m.ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("error finding message")
		}
		return nil, err
	}

	msg.Text = m.Text
	msg.Edited = true

	r.db.Where("id = ?", m.ID).Updates(msg)
	return msg, nil
}

func (r *Repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Message{}, "id = ?", id).Error
}

func (r *Repository) GetByChatID(id uuid.UUID, createdAt time.Time) ([]*Message, error) {
	var messages []*Message

	q := r.db.Where("chat_id = ?", id)

	if !createdAt.IsZero() {
		q = q.Where("created_at < ?", createdAt)

	}

	err := q.
		Order("created_at DESC").
		Limit(50).
		Find(&messages).
		Error

	return messages, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Message, error) {
	var m Message
	err := r.db.First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("message not found")
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) Search(search *Search, createdAt time.Time) ([]*Message, error) {
	var messages []*Message

	q := r.db.Where("user_id = ?", search.UserID)

	if !createdAt.IsZero() {
		q = q.Where("created_at < ?", createdAt)
	}

	err := q.
		Where("text ILIKE ?", "%"+search.Query+"%").
		Order("created_at DESC").
		Limit(50).
		Find(&messages).
		Error

	return messages, err
}

func (r *Repository) Read(chatID, userID uuid.UUID) error {
	return r.db.Model(&Message{}).
		Where("chat_id = ? AND user_id != ? AND is_read = ?", chatID, userID, false).
		UpdateColumn("is_read", true).Error
}
