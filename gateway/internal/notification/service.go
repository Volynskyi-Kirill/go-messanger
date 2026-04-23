package notification

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"messenger/shared/rabbitmq/events"

	"github.com/StradaOne/messenger/gateway/pkg/broker"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	notificationServiceStarted              = "Notification Service started"
	notificationServiceFailedToConsumeQueue = "Notification Service failed to consume queue"
	notificationServiceListeningForMessages = "Notification Service listening for messages"
	unknownEventType                        = "unknown event type"
	failedToUnmarshallCreatedEvent          = "failed to unmarshall created event"
	failedToUnmarshallReadEvent             = "failed to unmarshall read event"
)

type Service struct {
	channel *amqp.Channel
}

func NewService(ch *amqp.Channel) *Service {
	return &Service{channel: ch}
}

func (s *Service) Start() {
	go s.consume()
	slog.Info(notificationServiceStarted)
}

func (s *Service) consume() {
	msgs, err := s.channel.Consume(
		broker.QueueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		slog.Error(notificationServiceFailedToConsumeQueue)
		return
	}

	slog.Info(notificationServiceListeningForMessages)

	for msg := range msgs {
		s.handleMessage(msg)
	}
}

func (s *Service) handleMessage(msg amqp.Delivery) {
	switch msg.RoutingKey {
	case "message.created":
		s.handleCreated(msg)
	case "message.read":
		s.handleRead(msg)
	default:
		slog.Info(unknownEventType)
	}
}

func (s *Service) handleCreated(msg amqp.Delivery) {
	var event events.MessageCreatedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		slog.Error(failedToUnmarshallCreatedEvent)
		return
	}

	slog.Info(fmt.Sprintf("[NOTIFY] New message in chat %s from %s: %s", event.ChatID, event.SenderID, event.Text))
}

func (s *Service) handleRead(msg amqp.Delivery) {
	var event events.MessageReadEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		slog.Error(failedToUnmarshallReadEvent)
		return
	}

	slog.Info(
		"[notification] message read event",
		"reader_id", event.ReaderID,
		"chat_id", event.ChatID,
		"sender_id", event.SenderID,
	)
	// здесь будет push-уведомление
}
