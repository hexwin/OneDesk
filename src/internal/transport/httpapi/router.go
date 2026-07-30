package httpapi

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"

	"file-server/internal/domain"
	"file-server/internal/transport/websocket"
)

// Dependencies carries the minimal state the relay HTTP layer needs.
type Dependencies struct {
	Health domain.RelayHealth
	// StaticDir is the path to the web/ directory for serving the WebUI.
	// If empty, no static files are served.
	StaticDir string
}

// NewRouter builds the relay HTTP routes.
func NewRouter(deps Dependencies, wsHandler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler(deps.Health))
	mux.HandleFunc("/api/v1/sessions", notImplementedHandler)
	mux.HandleFunc("/api/v1/messages", notImplementedHandler)
	mux.HandleFunc("/api/v1/relay", notImplementedHandler)
	if wsHandler == nil {
		wsHandler = websocket.NewHandler(nil)
	}
	mux.Handle("/ws", wsHandler)

	// Serve WebUI static files if configured
	if deps.StaticDir != "" {
		mux.HandleFunc("/", staticFileHandler(deps.StaticDir))
	}

	return mux
}

func healthHandler(health domain.RelayHealth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(health)
	}
}

func staticFileHandler(dir string) http.HandlerFunc {
	fs := http.Dir(dir)
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		// Prevent directory traversal
		path = filepath.Clean(path)
		if strings.Contains(path, "..") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		f, err := fs.Open(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		stat, _ := f.Stat()
		if stat.IsDir() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f.(http.File))
	}
}
