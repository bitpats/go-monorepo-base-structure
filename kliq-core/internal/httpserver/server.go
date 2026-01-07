package httpserver

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kliqfi/kliq-core/internal/config"
	"github.com/kliqfi/kliq-core/internal/httpserver/middleware"
	"github.com/kliqfi/kliq-core/internal/services/otp"
	otpconfig "github.com/kliqfi/kliq-core/internal/services/otp/config"
	otphttp "github.com/kliqfi/kliq-core/internal/services/otp/http"
	"github.com/sirupsen/logrus"
)

// RegisterMiddlewares wires up global middlewares including logging, recovery,
// and path-based auth/other restrictions.
func RegisterMiddlewares(r *gin.Engine, logger *logrus.Logger, httpCfg config.HTTPConfig) {
	// Correlation ID middleware should be first to ensure it's available for all handlers
	r.Use(middleware.CorrelationID())
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(logger))

	// Path-based auth middleware: all paths require auth except those in AllowedPathsWithoutAuth
	r.Use(middleware.PathGuard(httpCfg.AllowedPathsWithoutAuth))
}

// RegisterRoutes registers all HTTP routes for the monorepo services.
// Services should be initialized separately using InitializeServices.
func RegisterRoutes(r *gin.Engine, services *Services) {
	// Healthcheck and meta
	r.GET("/v1/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API group
	api := r.Group("/api")

	// OTP service routes
	otpRouter := api.Group("/otp")
	otphttp.RegisterRoutes(otpRouter, services.OTPService)
}

// Services holds references to all initialized services for cleanup.
type Services struct {
	OTPService      *otp.Service
}

// InitializeServices initializes all services and returns them for lifecycle management.
func InitializeServices(logger *logrus.Logger) (*Services, error) {
	otpCfg, err := otpconfig.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load OTP service config: %w", err)
	}
	otpSvc, err := otp.NewService(otpCfg, logger)
	if err != nil {
		return nil, err
	}

	return &Services{
		OTPService:      otpSvc,
	}, nil
}

// Close closes all service database connections.
func (s *Services) Close() {
	if s.OTPService != nil {
		s.OTPService.Close()
	}
}


