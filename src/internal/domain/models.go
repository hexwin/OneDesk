package domain

import "time"

// RelaySession describes a relay connection lifecycle.
type RelaySession struct {
	ID        string    `json:"id"`
	Peer      string    `json:"peer,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RelayMessage is the smallest unit passed through the relay layer.
type RelayMessage struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id,omitempty"`
	Type      string    `json:"type"`
	Payload   []byte    `json:"payload,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// RelayHealth represents a minimal service health snapshot.
type RelayHealth struct {
	OK        bool      `json:"ok"`
	Service   string    `json:"service"`
	Timestamp time.Time `json:"timestamp"`
}

// RelayConfig captures values that the relay layer may care about.
type RelayConfig struct {
	Environment string `json:"environment,omitempty"`
	ServiceName  string `json:"service_name,omitempty"`
}
