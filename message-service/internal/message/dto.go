package message

import "github.com/google/uuid"

type CreateRequest struct {
	ChatID    uuid.UUID `json:"chat_id" binding:"required"`
	Text      string    `json:"text" binding:"required"`
	ReplyToID *string   `json:"reply_to_id"`
}

type UpdateRequest struct {
	Text string `json:"text" binding:"required"`
}

type SearchRequest struct {
	Query string `json:"query" binding:"required"`
}

func createMessageToInput(m *CreateRequest, userID uuid.UUID) *CreateMessageInput {
	return &CreateMessageInput{
		ChatID:    m.ChatID,
		UserID:    userID,
		Text:      m.Text,
		ReplyToID: m.ReplyToID,
	}
}

func updateMessageToInput(m *UpdateRequest, userID, messageID uuid.UUID) *UpdateMessageInput {
	return &UpdateMessageInput{
		MessageID: messageID,
		UserID:    userID,
		Text:      m.Text,
	}
}

func searchMessageToInput(m *SearchRequest, userID uuid.UUID) *SearchMessageInput {
	return &SearchMessageInput{
		UserID: userID,
		Query:  m.Query,
	}
}
