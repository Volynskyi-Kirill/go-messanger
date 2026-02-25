package message

import "github.com/google/uuid"

type CreateRequest struct {
	ChatID  uuid.UUID `json:"chat_id" binding:"required"`
	Content string    `json:"content" binding:"required"`
}

func messageToInput(m *CreateRequest, userID uuid.UUID) *MessageInput {
	return &MessageInput{
		ChatID:  m.ChatID,
		UserID:  userID,
		Content: m.Content,
	}
}
