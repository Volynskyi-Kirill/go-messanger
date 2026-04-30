package notification

import (
	"log/slog"
	"notification-service/pkg/broker"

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
	channel    *amqp.Channel
	connection *amqp.Connection
}

func NewService(conn *amqp.Connection, ch *amqp.Channel) *Service {
	return &Service{
		connection: conn,
		channel:    ch,
	}
}

func (s *Service) Start() {
	go s.consume()
	slog.Info(notificationServiceStarted)
}

func (s *Service) HealthStatus() string {
	if err := broker.CheckRabbitHealth(s.connection); err != nil {
		return "error"
	}

	return "ok"
}
