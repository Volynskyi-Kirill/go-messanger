package message

import "errors"

const (
	ErrMsgInvalidUUID   = "invalid uuid format"
	ErrMsgInternalError = "internal error"
)

var (
	ErrInvalidUUIDFormat      = errors.New(ErrMsgInvalidUUID)
	ErrMessageTextRequired    = errors.New("message text is required")
	ErrMessageTextTooLong     = errors.New("message text too long")
	ErrReplyToAnotherChat     = errors.New("\"reply to\" message is in another chat")
	ErrReplyToMessageNotFound = errors.New("\"reply to\" message not found")
	ErrSearchQueryRequired    = errors.New("text query is required")
	ErrInvalidCreatedAtFormat = errors.New("invalid created_at format")
	ErrMessageNotFound        = errors.New("message not found")
	ErrOnlyOwnerCanUpdate     = errors.New("only message owner can update")
	ErrOnlyOwnerCanDelete     = errors.New("only message owner can delete")
	ErrChatNotFound           = errors.New("chat not found")
	ErrUserNotChatMember      = errors.New("user is not a member of this chat")
	ErrUnauthorized           = errors.New("unauthorized")
	ErrUserNotFound           = errors.New("user not found")
)
