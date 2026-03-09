package message

import "github.com/google/uuid"

type CreateRequest struct {
	ChatID uuid.UUID `json:"chat_id" binding:"required"`
	Text   string    `json:"text" binding:"required"`
}

func messageToInput(m *CreateRequest, userID uuid.UUID) *MessageInput {
	return &MessageInput{
		ChatID: m.ChatID,
		UserID: userID,
		Text:   m.Text,
	}
}
