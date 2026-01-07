package config

import (
	"os"
	"time"

	"github.com/kliqfi/kliq-core/internal/constants"
)

// AppConfig is the root configuration for the monorepo.
// Each service now manages its own config internally.
type AppConfig struct {
	Env  string
	HTTP HTTPConfig
}

// HTTPConfig holds HTTP server related configuration.
type HTTPConfig struct {
	Address      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	// AllowedPathsWithoutAuth are paths that do not require authentication.
	// By default, all paths require authentication unless listed here.
	AllowedPathsWithoutAuth []string
}

// Load loads configuration from environment variables.
func Load() AppConfig {
	env := getenv("APP_ENV", "dev")

	httpCfg := HTTPConfig{
		Address:                getenv("HTTP_ADDRESS", ":8080"),
		ReadTimeout:            15 * time.Second,
		WriteTimeout:           15 * time.Second,
		IdleTimeout:            60 * time.Second,
		AllowedPathsWithoutAuth: constants.DefaultAllowedPathsWithoutAuth,
	}

	return AppConfig{
		Env:  env,
		HTTP: httpCfg,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}


