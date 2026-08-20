package session

import (
	"context"
	"encoding/json"
	"log/slog"
	"messenger/shared/kafka/events"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type kafkaReader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
	Close() error
}

type KafkaConsumer struct {
	reader          kafkaReader
	sessionsManager *SessionManager
}

func NewKafkaConsumer(reader kafkaReader, sm *SessionManager) *KafkaConsumer {
	return &KafkaConsumer{
		reader:          reader,
		sessionsManager: sm,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				slog.Info("Kafka consumer stopped due to context cancellation")
				return
			}
			slog.Error("Failed to read message from kafka", "err", err)
			continue
		}

		var event events.MessageEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			slog.Error("Failed to unmarshal event", "err", err)
			continue
		}

		recipientID, err := uuid.Parse(event.RecipientID)
		if err != nil {
			slog.Error("Failed to parse uuid", "id", event.RecipientID, "err", err)
			continue
		}

		if err := c.sessionsManager.SendToUser(recipientID, msg.Value); err != nil {
			slog.Debug("Failed to send message to user sessions", "user_id", recipientID, "err", err)
		}
	}
}
