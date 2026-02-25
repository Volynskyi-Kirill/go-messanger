package message

import (
	"errors"

	"github.com/google/uuid"
)

type MessageInput struct {
	ChatID  uuid.UUID `json:"chat_id" `
	UserID  uuid.UUID `json:"user_id"`
	Content string    `json:"content"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(input *MessageInput) (*Message, error) {
	m := &Message{
		ChatID:  input.ChatID,
		UserID:  input.UserID,
		Content: input.Content,
	}

	return s.repo.Create(m)
}

func (s *Service) Delete(id string) error {
	messageID := uuid.MustParse(id)

	message, err := s.repo.FindByID(messageID)
	if err != nil {
		return err
	}
	if message == nil {
		return errors.New("message not found")
	}

	return s.repo.Delete(messageID)
}

// GetByChatID TODO: check if chat exists
func (s *Service) GetByChatID(chatID string) ([]*Message, error) {
	id := uuid.MustParse(chatID)

	return s.repo.GetByChatID(id)
}
