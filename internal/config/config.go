// Package config loads runtime configuration from environment variables with
// sensible defaults, so the service runs out of the box for local development.
package config

import "os"

// Config holds the server runtime configuration.
type Config struct {
	Port        string // HTTP port to listen on
	AllowOrigin string // CORS allowed origin
	SeedDemo    bool   // populate sample data on startup
}

// Load reads configuration from the environment, applying defaults.
func Load() Config {
	return Config{
		Port:        getenv("LEGAL_PORT", "8080"),
		AllowOrigin: getenv("LEGAL_ALLOW_ORIGIN", "*"),
		SeedDemo:    getenv("LEGAL_SEED_DEMO", "true") != "false",
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
