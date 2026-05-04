package message

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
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

func (r *Repository) Create(m *Message) (*Message, error) {
	err := r.db.Create(m).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			switch pgErr.ConstraintName {
			case "messages_chat_id_fkey":
				return nil, ErrChatNotFound
			case "messages_user_id_fkey":
				return nil, ErrUserNotFound
			}
		}

		return nil, err
	}

	return m, err
}

func (r *Repository) Update(m *Message) (*Message, error) {
	var msg *Message

	err := r.db.First(&msg, "id = ?", m.ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMessageNotFound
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

func (r *Repository) GetByChatID(id uuid.UUID, createdAt time.Time, limit int) ([]*Message, error) {
	var messages []*Message

	q := r.db.Preload("Sender").
		Preload("ReplyTo").
		Preload("ReplyTo.Sender").
		Where("chat_id = ?", id)

	if !createdAt.IsZero() {
		q = q.Where("created_at < ?", createdAt)

	}

	err := q.
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).
		Error

	return messages, err
}

func (r *Repository) FindByID(id uuid.UUID) (*Message, error) {
	var m Message
	err := r.db.First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMessageNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) Search(search *Search, createdAt time.Time) ([]*Message, error) {
	var messages []*Message

	q := r.db.Preload("User").
		Preload("Chat").
		Joins("JOIN chat_members ON chat_members.chat_id = messages.chat_id").
		Where("chat_members.user_id = ?", search.UserID)

	if !createdAt.IsZero() {
		q = q.Where("messages.created_at < ?", createdAt)
	}

	err := q.
		Where("messages.text ILIKE ?", "%"+search.Query+"%").
		Order("messages.created_at DESC").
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
