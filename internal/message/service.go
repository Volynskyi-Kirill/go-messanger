package message

import (
	"errors"

	"github.com/google/uuid"
)

type MessageRepository interface {
	Create(*Message) (*Message, error)
	GetByChatID(chatID uuid.UUID) ([]*Message, error)
	FindByID(id uuid.UUID) (*Message, error)
	Delete(id uuid.UUID) error
}

type MessageInput struct {
	ChatID  uuid.UUID `json:"chat_id" `
	UserID  uuid.UUID `json:"user_id"`
	Content string    `json:"content"`
}

type Service struct {
	repo MessageRepository
}

func NewService(repo MessageRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(input *MessageInput) (*Message, error) {
	m := &Message{
		ChatID:  input.ChatID,
		UserID:  input.UserID,
		Content: input.Content,
	}

	m, err := s.repo.Create(m)
	if err != nil {
		return nil, errors.New("error creating message")
	}

	return m, nil
}

func (s *Service) Delete(id uuid.UUID) error {
	message, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("error finding message")
	}
	if message == nil {
		return errors.New("message not found")
	}

	err = s.repo.Delete(id)
	if err != nil {
		return errors.New("error deleting message")
	}
	return nil
}

// GetByChatID TODO: check if chat exists
func (s *Service) GetByChatID(chatID uuid.UUID) ([]*Message, error) {
	m, err := s.repo.GetByChatID(chatID)
	if err != nil {
		return nil, errors.New("error getting message")
	}

	return m, nil
}
