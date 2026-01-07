package document

import (
	"os"
)

// Config holds Document service configuration including DB connection and HTTP settings.
type Config struct {
	// Database configuration
	DBDriver       string
	DBDSN          string
	MigrationsDir  string

	// HTTP route prefix (optional, defaults to /api/v1/documents)
	RoutePrefix string
}

// LoadConfig loads Document service configuration from environment variables.
func LoadConfig() Config {
	return Config{
		DBDriver:      getenv("DOC_DB_DRIVER", "postgres"),
		DBDSN:         getenv("DOC_DB_DSN", "postgres://user:pass@localhost:5432/document?sslmode=disable"),
		MigrationsDir: "internal/services/document/migrations",
		RoutePrefix:   "/api/v1/documents",
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

