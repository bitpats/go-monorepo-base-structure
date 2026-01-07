package document

import (
	"database/sql"
	"github.com/sirupsen/logrus"
)

// Service represents the Document service with its dependencies.
type Service struct {
	db     *sql.DB
	logger *logrus.Logger
	config Config
}

// NewService creates a new Document service instance.
func NewService(cfg Config, logger *logrus.Logger) (*Service, error) {
	db, err := cfg.OpenDB()
	if err != nil {
		return nil, err
	}

	return &Service{
		db:     db,
		logger: logger,
		config: cfg,
	}, nil
}

// Close closes the database connection.
func (s *Service) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// GetDB returns the database connection (for use in handlers).
func (s *Service) GetDB() *sql.DB {
	return s.db
}

// GetLogger returns the logger instance.
func (s *Service) GetLogger() *logrus.Logger {
	return s.logger
}

