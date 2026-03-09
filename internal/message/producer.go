package message

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/StradaOne/messenger/internal/notification"
	"github.com/StradaOne/messenger/pkg/broker"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	channel *amqp.Channel
}

func NewProducer(ch *amqp.Channel) *Producer {
	return &Producer{channel: ch}
}

func (p *Producer) PublishMessageCreated(ctx context.Context, event notification.MessageCreatedEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("error while marshaling event to json: %w", err)
	}

	err = p.channel.PublishWithContext(ctx,
		broker.ExchangeName,
		"message.created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        data,
		},
	)
	if err != nil {
		return fmt.Errorf("error while publishing message in producer: %w", err)
	}

	slog.Info("Published message.created event for message",
		"messageID", event.MessageID,
	)
	return nil
}
