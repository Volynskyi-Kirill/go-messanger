package broker

import (
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeName = "messenger"
	QueueName    = "notifications"
)

func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("error while dialing amqp connection: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("error while opening amqp connection channel: %w", err)
	}

	defer func() {
		if err != nil {
			conn.Close()
			ch.Close()
		}
	}()

	err = ch.ExchangeDeclare(
		ExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("error while declaring amqp exchange: %w", err)
	}

	slog.Info("Connected to RabbitMQ")
	return conn, ch, nil
}

func CheckRabbitHealth(conn *amqp.Connection) error {
	if conn == nil || conn.IsClosed() {
		return fmt.Errorf("amqp connection is closed")
	}

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open amqp connection channel: %w", err)
	}
	defer ch.Close()

	err = ch.ExchangeDeclarePassive(
		ExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("amqp exchange check failed: %w", err)
	}

	return nil
}
