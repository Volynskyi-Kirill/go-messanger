package events

import "github.com/google/uuid"

const MessageCreatedRoutingKey = "message.created"

type MessageCreatedEvent struct {
	MessageID string `json:"message_id"`
	ChatID    string `json:"chat_id"`
	SenderID  string `json:"sender_id"`
	Text      string `json:"text"`
}

func NewMessageCreatedEvent(messageID, chatID, senderID uuid.UUID, text string) MessageCreatedEvent {
	return MessageCreatedEvent{
		MessageID: messageID.String(),
		ChatID:    chatID.String(),
		SenderID:  senderID.String(),
		Text:      text,
	}
}
