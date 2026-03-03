package chat

import "github.com/google/uuid"

type AddMemberRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
}
