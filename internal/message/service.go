package message

import (
	"context"
	"log/slog"
	"time"

	"github.com/StradaOne/messenger/internal/notification"
	"github.com/google/uuid"
)

type Service struct {
	//...
	producer Producer
}

func NewService(p Producer) *Service {
	return &Service{producer: p}
}

// TODO merge with task-b (for now mock)
func (s *Service) CreateMessage(ctx context.Context) (*Message, error) {
	// msg, err := s.repo.Create(...)

	now := time.Now()
	msg := &Message{
		ID:        uuid.New(),
		ChatID:    uuid.New(),
		UserID:    uuid.New(),
		Content:   "Mock message content",
		Edited:    false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	event := notification.MessageCreatedEvent{
		MessageID: msg.ID.String(),
		ChatID:    msg.ChatID.String(),
		SenderID:  msg.UserID.String(),
		Content:   msg.Content,
	}
	if err := s.producer.PublishMessageCreated(ctx, event); err != nil {
		slog.Error("Failed to publish notification event",
			"err", err,
		)
	}

	return msg, nil
}
