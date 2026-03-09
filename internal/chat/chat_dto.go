package chat

import "github.com/google/uuid"

type CreateChatRequest struct {
	Type          ChatType   `json:"type" binding:"required,oneof=direct group"`
	Name          *string    `json:"name"`
	ParticipantID *uuid.UUID `json:"participant_id"`
}

func createChatRequestToInput(c *CreateChatRequest, userID uuid.UUID) *CreateChatInput {
	return &CreateChatInput{
		Type:          c.Type,
		Name:          c.Name,
		CreatorID:     userID,
		ParticipantID: c.ParticipantID,
	}
}
