package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

var errNotImplemented = errors.New("not implemented")

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    false,
		"error": errNotImplemented.Error(),
	})
}
