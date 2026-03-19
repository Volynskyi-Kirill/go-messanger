package broker

import (
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeName          = "messenger"
	NotificationQueueName = "notifications"
	ChatMembersQueueName  = "chat-members"
	messageRoutingPattern = "message.*"
)

func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, fmt.Errorf("Error while dialing amqp connection: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("Error while opening amqp connection channel: %w", err)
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
		return nil, nil, fmt.Errorf("Error while declaring amqp exchange: %w", err)
	}

	_, err = ch.QueueDeclare(NotificationQueueName, true, false, false, false, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("Error while declaring notification queue: %w", err)
	}

	err = ch.QueueBind(
		NotificationQueueName,
		messageRoutingPattern,
		ExchangeName,
		false,
		nil,
	)

	if err != nil {
		return nil, nil, fmt.Errorf("Error while binding notification queue to exchange: %w", err)
	}

	_, err = ch.QueueDeclare(ChatMembersQueueName, true, false, false, false, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("Error while declaring chat members queue: %w", err)
	}

	err = ch.QueueBind(
		ChatMembersQueueName,
		messageRoutingPattern,
		ExchangeName,
		false,
		nil,
	)

	if err != nil {
		return nil, nil, fmt.Errorf("Error while binding chat members queue to exchange: %w", err)
	}

	slog.Info("Connected to RabbitMQ")
	return conn, ch, nil
}
