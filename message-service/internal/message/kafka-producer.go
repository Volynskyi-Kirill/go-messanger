package message

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"messenger/shared/kafka/events"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type kafkaWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type KafkaProducer struct {
	writer kafkaWriter
}

func NewKafkaProducer(w kafkaWriter) *KafkaProducer {
	return &KafkaProducer{
		writer: w,
	}
}

func (p *KafkaProducer) Publish(ctx context.Context, userIds []uuid.UUID, m Message) error {
	var messages []kafka.Message

	for _, id := range userIds {
		event := events.NewMessageEvent(m.ID, m.ChatID, m.Sender.ID, id, m.Text)
		data, err := json.Marshal(event)
		if err != nil {
			slog.Error("Error while marshaling event to json", "err", err, "event", event)
			continue
		}

		msg := kafka.Message{
			Key:   []byte(id.String()),
			Value: data,
		}

		messages = append(messages, msg)
	}

	err := p.writer.WriteMessages(ctx, messages...)
	if err != nil {
		return fmt.Errorf("error while writing messages in kafka writer: %w", err)
	}

	return nil
}
