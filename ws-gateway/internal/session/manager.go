package session

import (
	"sync"

	"github.com/google/uuid"
	"github.com/olahol/melody"
)

type SessionManager struct {
	mu       sync.RWMutex
	sessions (map[uuid.UUID]*melody.Session)
}
