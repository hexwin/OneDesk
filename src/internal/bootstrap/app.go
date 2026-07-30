package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"file-server/internal/domain"
	"file-server/internal/transport/httpapi"
	ws "file-server/internal/transport/websocket"
)

// App wires the relay skeleton together.
type App struct {
	Config Config
	server *http.Server
}

// NewApp constructs the relay application with stub transports.
func NewApp(cfg Config) *App {
	h := httpapi.NewRouter(httpapi.Dependencies{
		Health: domain.RelayHealth{
			OK:        true,
			Service:   cfg.ServiceName,
			Timestamp: time.Now().UTC(),
		},
		StaticDir: cfg.StaticDir,
	}, ws.NewHandler(nil))
	return &App{
		Config: cfg,
		server: &http.Server{
			Addr:         cfg.HTTPAddr,
			Handler:      h,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
	}
}

// Run starts the HTTP server and shuts it down when the context is cancelled.
func (a *App) Run(ctx context.Context) error {
	if a == nil || a.server == nil {
		return errors.New("relay app is not initialized")
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Config.ShutdownTimeout)
		defer cancel()
		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown relay server: %w", err)
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return ctx.Err()
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
