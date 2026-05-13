package session

import (
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/olahol/melody"
)

type Handler struct {
	manager *SessionManager
}

func NewHandler(m *SessionManager) *Handler {
	return &Handler{
		manager: m,
	}
}

var (
	ErrNoUserID  = errors.New("No user id")
	ErrInvalidID = errors.New("Invalid id format")
)

func (h *Handler) HandleConnect(s *melody.Session) {
	userIDStr := s.Request.Header.Get("X-User-ID")
	if userIDStr == "" {
		s.Close()
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		slog.Error("expected valid uuid", "uuid", userID)
		s.Close()
		return
	}

	s.Set("user_id", userID)
	h.manager.Register(userID, s)
}

func (h *Handler) HandleDisconnect(s *melody.Session) {
	userID, err := h.getUserID(s)
	if err != nil {
		slog.Error("Error while disconnecting", "err", err)
		return
	}

	h.manager.Unregister(userID, s)
}

func (h *Handler) getUserID(s *melody.Session) (uuid.UUID, error) {
	value, exists := s.Get("user_id")
	if !exists {
		return uuid.UUID{}, ErrNoUserID
	}

	id, ok := value.(uuid.UUID)
	if !ok {
		return uuid.UUID{}, ErrInvalidID
	}

	return id, nil
}
