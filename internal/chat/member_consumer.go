package chat

import (
	"encoding/json"
	"log/slog"

	"github.com/StradaOne/messenger/events"
	"github.com/StradaOne/messenger/pkg/broker"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MemberConsumer struct {
	memberRepo MemberRepository
	channel    *amqp.Channel
}

func NewMemberConsumer(memberRepo MemberRepository, channel *amqp.Channel) *MemberConsumer {
	return &MemberConsumer{
		memberRepo: memberRepo,
		channel:    channel,
	}
}

func (c *MemberConsumer) ListenChannel() {
	go c.consume()
}

func (c *MemberConsumer) consume() {
	msgs, err := c.channel.Consume(
		broker.ChatMembersQueueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		slog.Error("Error consuming messages from channel",
			"err", err,
			"queue", broker.ChatMembersQueueName,
		)
		return
	}

	for msg := range msgs {
		c.handleMessage(msg)
	}
}

func (c *MemberConsumer) handleMessage(msg amqp.Delivery) {
	switch msg.RoutingKey {
	case events.MessageCreatedRoutingKey:
		c.handleCreated(msg)
	}
}

func (c *MemberConsumer) handleCreated(msg amqp.Delivery) {
	var event events.MessageCreatedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		slog.Error("Error while parsing msg from channel",
			"err", err,
		)
		return
	}

	chatID, err := uuid.Parse(event.ChatID)
	if err != nil {
		slog.Error("Error while parsing chat_id from message.created event",
			"err", err,
			"chatID", event.ChatID,
		)
		return
	}

	senderID, err := uuid.Parse(event.SenderID)
	if err != nil {
		slog.Error("Error while parsing sender_id from message.created event",
			"err", err,
			"senderID", event.SenderID,
		)
		return
	}

	if err := c.memberRepo.UpdateUnreadCount(chatID, senderID); err != nil {
		slog.Error("Error updating unread count",
			"err", err,
			"chatID", chatID,
			"senderID", senderID,
		)
	}
}
