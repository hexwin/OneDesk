package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"file-server/internal/bootstrap"
)

func main() {
	// Load .hidden.cfg if exists
	loadHiddenCfg()

	cfg := bootstrap.LoadConfig()
	app := bootstrap.NewApp(cfg)

	ctx, stop := signalContext()
	defer stop()

	log.Printf("relay listening on %s", cfg.HTTPAddr)
	if err := app.Run(ctx); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func loadHiddenCfg() {
	cwd, _ := os.Getwd()
	candidates := []string{
		filepath.Join(cwd, ".hidden.cfg"),
		filepath.Join(cwd, "..", ".hidden.cfg"),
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
		if key != "" && os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}
