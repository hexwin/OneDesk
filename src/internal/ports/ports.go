package ports

import (
	"context"

	"file-server/internal/domain"
)

// SessionStore is the persistence boundary for relay sessions.
type SessionStore interface {
	Health(ctx context.Context) error
	List(ctx context.Context) ([]domain.RelaySession, error)
	Get(ctx context.Context, id string) (domain.RelaySession, error)
	Save(ctx context.Context, session domain.RelaySession) error
	Delete(ctx context.Context, id string) error
}

// MessageStore is the persistence boundary for relay messages.
type MessageStore interface {
	Health(ctx context.Context) error
	ListBySession(ctx context.Context, sessionID string) ([]domain.RelayMessage, error)
	Save(ctx context.Context, message domain.RelayMessage) error
}

// WebSocketHub is the contract used by the websocket transport.
type WebSocketHub interface {
	Health(ctx context.Context) error
	Broadcast(ctx context.Context, message domain.RelayMessage) error
}
