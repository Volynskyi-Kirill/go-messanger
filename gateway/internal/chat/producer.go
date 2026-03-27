package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/StradaOne/messenger/gateway/pkg/broker"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	channel *amqp.Channel
}

func NewProducer(ch *amqp.Channel) *Producer {
	return &Producer{channel: ch}
}

func (p *Producer) Publish(ctx context.Context, routingKey string, event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("error while marshaling event to json: %w", err)
	}

	err = p.channel.PublishWithContext(ctx,
		broker.ExchangeName,
		routingKey,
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

	slog.Info("Published event", "routingKey", routingKey)
	return nil
}
