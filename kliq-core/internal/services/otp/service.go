package otp

import (
	"github.com/kliqfi/kliq-core/internal/services/otp/config"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// Service represents the OTP service with its dependencies.
type Service struct {
	db     *gorm.DB
	logger *logrus.Logger
	cfg    *config.Config
}

// NewService creates a new OTP service instance.
func NewService(cfg *config.Config, logger *logrus.Logger) (*Service, error) {
	db, err := cfg.OpenDB()
	if err != nil {
		return nil, err
	}

	return &Service{
		db:     db,
		logger: logger,
		cfg:    cfg,
	}, nil
}

// Close closes the database connection.
func (s *Service) Close() error {
	if s.db != nil {
		sqlDB, err := s.db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// GetDB returns the database connection (for use in handlers).
func (s *Service) GetDB() *gorm.DB {
	return s.db
}

// GetLogger returns the logger instance.
func (s *Service) GetLogger() *logrus.Logger {
	return s.logger
}

