package message

import (
	"context"
	"errors"
	"log/slog"

	"github.com/StradaOne/messenger/internal/chat"
	"github.com/StradaOne/messenger/internal/notification"
	"github.com/google/uuid"
)

type MessageRepository interface {
	Create(*Message) (*Message, error)
	GetByChatID(chatID uuid.UUID) ([]*Message, error)
	FindByID(id uuid.UUID) (*Message, error)
	Delete(id uuid.UUID) error
}

type MessageInput struct {
	ChatID uuid.UUID `json:"chat_id" `
	UserID uuid.UUID `json:"user_id"`
	Text   string    `json:"text"`
}

type Service struct {
	repo       MessageRepository
	memberRepo chat.MemberRepository
	chatRepo   chat.ChatRepository
	producer   Producer
}

func NewService(repo MessageRepository, p Producer, memberRepo chat.MemberRepository, chatRepo chat.ChatRepository) *Service {
	return &Service{repo: repo, producer: p, memberRepo: memberRepo, chatRepo: chatRepo}
}

func (s *Service) Create(ctx context.Context, input *MessageInput) (*Message, error) {
	m := &Message{
		ChatID: input.ChatID,
		UserID: input.UserID,
		Text:   input.Text,
	}

	//TODO: create and updateUnreadCount transaction? (later)
	m, err := s.repo.Create(m)
	if err != nil {
		return nil, errors.New("error creating message")
	}

	c, err := s.chatRepo.FindByID(input.ChatID)
	if err != nil {
		return nil, err
	}

	if c.Type == chat.ChatGroup {
		err = s.memberRepo.UpdateUnreadCount(input.ChatID, input.UserID)
	}

	event := notification.NewMessageCreatedEvent(m.ID, m.ChatID, m.UserID, m.Text)
	if err := s.producer.PublishMessageCreated(ctx, event); err != nil {
		slog.Error("Failed to publish notification event",
			"err", err,
		)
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
