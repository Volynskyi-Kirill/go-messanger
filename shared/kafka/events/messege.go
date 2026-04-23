package events

import "github.com/google/uuid"

const MessageTopic = "message"
type MessageEvent struct {
	MessageID   uuid.UUID `json:"message_id"`
	ChatID      uuid.UUID `json:"chat_id"`
	SenderID    uuid.UUID `json:"sender_id"`
	RecipientID uuid.UUID `json:"recipient_id"`
	Text        string    `json:"text"`
}
