package events

import "github.com/google/uuid"

const MessageTopic = "message"

type MessageEvent struct {
	MessageID   string `json:"message_id"`
	ChatID      string `json:"chat_id"`
	SenderID    string `json:"sender_id"`
	RecipientID string `json:"recipient_id"`
	Text        string `json:"text"`
}

func NewMessageEvent(messageID, chatID, senderID, recipientID uuid.UUID, text string) *MessageEvent {
	return &MessageEvent{
		MessageID:   messageID.String(),
		ChatID:      chatID.String(),
		SenderID:    senderID.String(),
		RecipientID: recipientID.String(),
		Text:        text,
	}
}
