package events

import "github.com/google/uuid"

const MessageCreatedRoutingKey = "message.created"
const MessageReadRoutingKey = "message.read"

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

type MessageReadEvent struct {
	ChatID   string `json:"chat_id"`
	ReaderID string `json:"reader_id"`
	SenderID string `json:"sender_id"`
}

func NewMessageReadEvent(chatID, readerID, senderID uuid.UUID) MessageReadEvent {
	return MessageReadEvent{
		ChatID:   chatID.String(),
		ReaderID: readerID.String(),
		SenderID: senderID.String(),
	}
}
