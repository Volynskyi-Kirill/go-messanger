package message

import (
	"errors"
	"net/http"
)

func mapCreateError(err error) (status int, message string, mapped bool) {
	if errors.Is(err, ErrMessageTextRequired) ||
		errors.Is(err, ErrMessageTextTooLong) ||
		errors.Is(err, ErrInvalidUUIDFormat) ||
		errors.Is(err, ErrReplyToAnotherChat) {
		return http.StatusBadRequest, err.Error(), true
	}

	if errors.Is(err, ErrChatNotFound) ||
		errors.Is(err, ErrUserNotFound) ||
		errors.Is(err, ErrReplyToMessageNotFound) {
		return http.StatusNotFound, err.Error(), true
	}

	return 0, "", false
}

func mapUpdateError(err error) (status int, message string, mapped bool) {
	if errors.Is(err, ErrMessageTextRequired) ||
		errors.Is(err, ErrMessageTextTooLong) {
		return http.StatusBadRequest, err.Error(), true
	}

	if errors.Is(err, ErrOnlyOwnerCanUpdate) {
		return http.StatusForbidden, err.Error(), true
	}

	if errors.Is(err, ErrMessageNotFound) {
		return http.StatusNotFound, err.Error(), true
	}

	return 0, "", false
}

func mapDeleteError(err error) (status int, message string, mapped bool) {
	if errors.Is(err, ErrOnlyOwnerCanDelete) {
		return http.StatusForbidden, err.Error(), true
	}

	if errors.Is(err, ErrMessageNotFound) {
		return http.StatusNotFound, err.Error(), true
	}

	return 0, "", false
}

func mapGetByChatIDError(err error) (status int, message string, mapped bool) {
	if errors.Is(err, ErrInvalidCreatedAtFormat) || errors.Is(err, ErrLimitOutOfBounds) {
		return http.StatusBadRequest, err.Error(), true
	}

	if errors.Is(err, ErrUserNotChatMember) {
		return http.StatusForbidden, err.Error(), true
	}

	if errors.Is(err, ErrChatNotFound) {
		return http.StatusNotFound, err.Error(), true
	}

	if errors.Is(err, ErrUnauthorized) {
		return http.StatusUnauthorized, err.Error(), true
	}

	return 0, "", false
}

func mapSearchError(err error) (status int, message string, mapped bool) {
	if errors.Is(err, ErrSearchQueryRequired) ||
		errors.Is(err, ErrInvalidCreatedAtFormat) {
		return http.StatusBadRequest, err.Error(), true
	}

	return 0, "", false
}
