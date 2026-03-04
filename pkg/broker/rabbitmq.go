package broker

import (
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

const QueueName = "notifications"

func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, fmt.Errorf("Error while opening amqp connection channel: %w", err)
	}
	_, err = ch.QueueDeclare(
		QueueName,
		true,
		false,
		false,
		false,
		nil,
	)

	slog.Info("Connected to RabbitMQ")
	return conn, ch, nil
}
