package websocket

import (
	"encoding/json"
	"net/http"

	"file-server/internal/ports"
)

// Handler is a stub websocket endpoint for the relay architecture.
type Handler struct {
	Hub ports.WebSocketHub
}

// NewHandler returns an HTTP handler that currently reports not implemented.
func NewHandler(hub ports.WebSocketHub) http.Handler {
	return &Handler{Hub: hub}
}

// ServeHTTP keeps the relay scaffold compile-safe until the real websocket stack lands.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    false,
		"error": "websocket relay is not implemented",
	})
}
