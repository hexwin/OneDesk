package bootstrap

import (
	"os"
	"strconv"
	"time"
)

// Config holds relay service settings.
type Config struct {
	HTTPAddr        string
	ShutdownTimeout  time.Duration
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	Environment      string
	ServiceName      string
	StaticDir        string
}

// LoadConfig builds a Config from environment variables.
func LoadConfig() Config {
	return Config{
		HTTPAddr:       env("RELAY_HTTP_ADDR", ":9100"),
		ShutdownTimeout: durationEnv("RELAY_SHUTDOWN_SECONDS", 10*time.Second),
		ReadTimeout:     durationEnv("RELAY_READ_TIMEOUT_SECONDS", 15*time.Second),
		WriteTimeout:    durationEnv("RELAY_WRITE_TIMEOUT_SECONDS", 15*time.Second),
		Environment:    env("RELAY_ENV", "development"),
		ServiceName:    env("RELAY_SERVICE_NAME", "relay"),
		StaticDir:      env("RELAY_STATIC_DIR", ""),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
