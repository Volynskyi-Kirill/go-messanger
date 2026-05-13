package session

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/google/uuid"
	"github.com/olahol/melody"
)

var ErrNoSession = errors.New("no session for this user ID")

type SessionManager struct {
	mu       sync.RWMutex
	sessions (map[uuid.UUID][]*melody.Session)
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[uuid.UUID][]*melody.Session),
	}
}

func (sm *SessionManager) SendToUser(userID uuid.UUID, msg []byte) error {
	sm.mu.RLock()
	userSessions, exist := sm.sessions[userID]
	if !exist || len(userSessions) == 0 {
		sm.mu.RUnlock()
		return ErrNoSession
	}

	sessions := slices.Clone(userSessions)
	sm.mu.RUnlock()

	var sendErr error
	for _, s := range sessions {
		if s == nil {
			continue
		}

		if err := s.Write(msg); err != nil {
			sendErr = errors.Join(sendErr, fmt.Errorf("send to session for user %s: %w", userID.String(), err))
		}
	}

	return sendErr
}

func (sm *SessionManager) Register(userID uuid.UUID, session *melody.Session) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sessions := sm.sessions[userID]
	for _, s := range sessions {
		if s == session {
			return
		}
	}

	slog.Info("new session registered", slog.String("user_id", userID.String()))
	sm.sessions[userID] = append(sessions, session)
}

func (sm *SessionManager) Unregister(userID uuid.UUID, session *melody.Session) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	userSessions, exist := sm.sessions[userID]
	if !exist {
		return
	}

	for i, s := range userSessions {
		if s == session {
			userSessions = slices.Delete(userSessions, i, i+1)
			slog.Info("this session closed", slog.String("user_id", userID.String()))
			break
		}
	}

	if len(userSessions) == 0 {
		delete(sm.sessions, userID)
		return
	}

	sm.sessions[userID] = userSessions
}
