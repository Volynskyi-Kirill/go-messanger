package message

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"messenger/shared/rabbitmq/events"

	"github.com/google/uuid"
)

type MessageRepository interface {
	Ping() error
	Create(*Message) (*Message, error)
	Update(*Message) (*Message, error)
	GetByChatID(chatID uuid.UUID, createdAt time.Time, limit int) ([]*Message, error)
	FindByID(id uuid.UUID) (*Message, error)
	Delete(id uuid.UUID) error
	Search(search *Search, createdAt time.Time) ([]*Message, error)
	Read(chatID, userID uuid.UUID) error
}

type CreateMessageInput struct {
	ChatID    uuid.UUID `json:"chat_id" `
	UserID    uuid.UUID `json:"user_id"`
	Text      string    `json:"text"`
	ReplyToID *string   `json:"reply_to_id"`
}

type UpdateMessageInput struct {
	UserID    uuid.UUID `json:"user_id"`
	MessageID uuid.UUID `json:"message_id"`
	Text      string    `json:"text"`
}

type SearchMessageInput struct {
	UserID uuid.UUID `json:"user_id"`
	Query  string    `json:"query"`
}

type Service struct {
	repo          MessageRepository
	producer      Producer
	kafkaProducer *KafkaProducer
	chatClient    ChatClient
}

func NewService(repo MessageRepository, p Producer, chat ChatClient, kafkaP *KafkaProducer) *Service {
	return &Service{repo: repo, producer: p, chatClient: chat, kafkaProducer: kafkaP}
}

func (s *Service) HealthStatus() string {
	if err := s.repo.Ping(); err != nil {
		return "error"
	}

	return "ok"
}

func (s *Service) Create(ctx context.Context, input *CreateMessageInput, authHeader string) (*Message, error) {
	if len(input.Text) == 0 {
		return nil, ErrMessageTextRequired
	}

	if utf8.RuneCountInString(input.Text) > 1000 {
		return nil, ErrMessageTextTooLong
	}

	message := &Message{
		ChatID: input.ChatID,
		UserID: input.UserID,
		Text:   input.Text,
	}

	if input.ReplyToID != nil {
		replyToMessageID, err := uuid.Parse(*input.ReplyToID)
		if err != nil {
			return nil, fmt.Errorf("error creating message: %w", ErrInvalidUUIDFormat)

		}

		m, err := s.repo.FindByID(replyToMessageID)
		if err != nil {
			if errors.Is(err, ErrMessageNotFound) {
				return nil, fmt.Errorf("error creating message: %w", ErrReplyToMessageNotFound)
			}
			return nil, fmt.Errorf("error creating message: error finding \"reply to\" message: %w", err)
		}

		if m.ChatID != message.ChatID {
			return nil, ErrReplyToAnotherChat

		}

		message.ReplyToID = &replyToMessageID
	}

	m, err := s.repo.Create(message)
	if err != nil {
		return nil, fmt.Errorf("error creating message: %w", err)
	}

	event := events.NewMessageCreatedEvent(m.ID, m.ChatID, m.UserID, m.Text)
	if err := s.producer.Publish(ctx, events.MessageCreatedRoutingKey, event); err != nil {
		slog.Error("Failed to publish notification event",
			"err", err,
		)
		return m, nil
	}

	chatMembers, err := s.chatClient.GetChatMembers(ctx, m.ChatID.String(), authHeader)
	if err != nil {
		slog.Error("Failed to get chat members for message created event",
			"err", err,
			"chat_id", m.ChatID,
		)
		return m, nil
	}

	userIds := make([]uuid.UUID, 0, len(chatMembers))
	for _, member := range chatMembers {
		userIds = append(userIds, member.UserID)
	}
	if err := s.kafkaProducer.Publish(ctx, userIds, *m); err != nil {
		slog.Error("Failed to publish message created event to kafka",
			"err", err,
			"message_id", m.ID,
			"chat_id", m.ChatID,
		)
	}
	return m, nil
}

func (s *Service) Update(input *UpdateMessageInput) (*Message, error) {
	m, err := s.repo.FindByID(input.MessageID)
	if err != nil {
		return nil, fmt.Errorf("error updating message: %w", err)
	}

	if m.UserID != input.UserID {
		return nil, ErrOnlyOwnerCanUpdate
	}

	if len(input.Text) == 0 {
		return nil, ErrMessageTextRequired
	}

	if utf8.RuneCountInString(input.Text) > 1000 {
		return nil, ErrMessageTextTooLong
	}

	message := &Message{
		ID:     m.ID,
		UserID: input.UserID,
		Text:   input.Text,
	}

	updatedMessage, err := s.repo.Update(message)
	if err != nil {
		return nil, fmt.Errorf("error updating message: %w", err)
	}

	return updatedMessage, nil
}

func (s *Service) Delete(userID, messageID uuid.UUID) error {
	m, err := s.repo.FindByID(messageID)
	if err != nil {
		return fmt.Errorf("error deleting message: %w", err)
	}

	if m.UserID != userID {
		return ErrOnlyOwnerCanDelete
	}

	err = s.repo.Delete(messageID)
	if err != nil {
		return fmt.Errorf("error deleting message: %w", err)
	}
	return nil
}

func (s *Service) GetByChatID(ctx context.Context, chatID, userID uuid.UUID, authHeader, createdAt string, limit int) ([]*Message, *string, error) {
	var t time.Time
	var err error

	if err := validateLimit(limit); err != nil {
		return nil, nil, err
	}

	err = s.chatClient.CheckMembership(ctx, chatID, userID, authHeader)
	if err != nil {
		return nil, nil, fmt.Errorf("error getting message: %w", err)
	}

	if createdAt == "" {
		t = time.Time{}
	} else {
		t, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, nil, fmt.Errorf("error getting message: %w", ErrInvalidCreatedAtFormat)
		}
	}

	m, err := s.repo.GetByChatID(chatID, t, limit+1)
	if err != nil {
		return nil, nil, fmt.Errorf("error getting message: %w", err)
	}

	var nextCursor *string
	if len(m) > limit {
		m = m[:limit]
		cursor := m[len(m)-1].CreatedAt.Format(time.RFC3339Nano)
		nextCursor = &cursor
	}

	return m, nextCursor, nil
}

func (s *Service) Search(input *SearchMessageInput, createdAt string) ([]*Message, error) {
	var t time.Time
	var err error

	if len(input.Query) == 0 {
		return nil, ErrSearchQueryRequired
	}

	if createdAt == "" {
		t = time.Time{}
	} else {
		t, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("error getting message: %w", ErrInvalidCreatedAtFormat)
		}
	}

	search := &Search{
		UserID: input.UserID,
		Query:  input.Query,
	}

	m, err := s.repo.Search(search, t)
	if err != nil {
		return nil, fmt.Errorf("error getting message: %w", err)
	}

	return m, nil
}
