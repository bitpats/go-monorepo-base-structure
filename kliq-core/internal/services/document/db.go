package document

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// OpenDB opens a database connection for the Document service.
func (cfg *Config) OpenDB() (*sql.DB, error) {
	db, err := sql.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("document service: open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("document service: ping db: %w", err)
	}
	return db, nil
}

