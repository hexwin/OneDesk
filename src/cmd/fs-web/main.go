package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"file-server/core"
	"file-server/web"
)


func main() {

	// Load .hidden.cfg if exists (actual credentials)
	loadHiddenCfg()

	root := env("FS_FILES_DIR", defaultFilesDir())
	username := env("FS_USERNAME", "admin")
	password := env("FS_PASSWORD", "admin")
	secret := env("FS_SECRET_KEY", "file-server-session-key-default")
	port := env("FS_PORT", "9000")
	sessionTTL := daysTTL("FS_SESSION_DAYS", 30)
	tokenTTL := daysTTL("FS_TOKEN_DAYS", 30)


	mgr, err := core.NewManager(root, username, password, secret, sessionTTL, tokenTTL)
	if err != nil {
		log.Fatal(err)
	}

	// Load access control config
	accessCfg := findAccessCfg()
	if accessCfg != "" {
		ac, err := core.LoadAccessConfig(accessCfg)
		if err != nil {
			log.Printf("Warning: failed to load access.cfg: %v", err)
		} else {
			mgr.Access = ac
			log.Printf("Access control loaded: %d rules", len(ac.Rules))
		}
	}

	srv, err := web.NewServer(mgr, port)
	if err != nil {
		log.Fatal(err)
	}

	// Start Node adapter subprocess
	srv.StartAdapter()

	mux := http.NewServeMux()
	srv.Routes(mux)

	httpServer := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Graceful shutdown on signal (platform-specific)
	ctx, stop := signalContext()
	defer stop()
	go func() {
		<-ctx.Done()
		log.Println("Shutting down...")
		srv.StopAdapter()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		httpServer.Shutdown(shutdownCtx)
	}()

	log.Printf("Files directory: %s", root)
	log.Printf("Listening on http://0.0.0.0:%s", port)
	log.Printf("Auth enabled, username: %s", username)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func daysTTL(key string, days int) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			return time.Duration(parsed) * 24 * time.Hour
		}
	}
	return time.Duration(days) * 24 * time.Hour
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		cwd, _ := os.Getwd()
		return cwd
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func defaultFilesDir() string {
	// Prefer files/ next to the executable (publish layout), then repo-relative.
	base := exeDir()
	besideExe := filepath.Join(base, "files")
	if st, err := os.Stat(besideExe); err == nil && st.IsDir() {
		return besideExe
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "files"
	}
	return filepath.Clean(filepath.Join(cwd, "..", "files"))
}

// loadHiddenCfg reads .hidden.cfg and sets env vars.
// Format: KEY="VALUE" per line, # comments supported.
func loadHiddenCfg() {
	base := exeDir()
	candidates := []string{
		filepath.Join(base, ".hidden.cfg"),
		filepath.Join(base, "..", ".hidden.cfg"),
		filepath.Join(base, "..", "scripts", ".hidden.cfg"),
		filepath.Join(defaultFilesDir(), ".hidden.cfg"),
		filepath.Join(defaultFilesDir(), "..", ".hidden.cfg"),
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			readCfgFile(path)
			return
		}
	}
}

func readCfgFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"`)
		if key == "" {
			continue
		}
		existing := os.Getenv(key)
		if existing == "" {
			os.Setenv(key, val)
		}
	}
}

func findAccessCfg() string {
	base := exeDir()
	filesRoot := env("FS_FILES_DIR", defaultFilesDir())
	candidates := []string{
		filepath.Join(base, "access.cfg"),
		filepath.Join(base, "..", "access.cfg"),
		filepath.Join(base, "..", "scripts", "access.cfg"),
		filepath.Join(filesRoot, "access.cfg"),
		filepath.Join(filesRoot, "..", "access.cfg"),
		filepath.Join(defaultFilesDir(), "access.cfg"),
		filepath.Join(defaultFilesDir(), "..", "access.cfg"),
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
