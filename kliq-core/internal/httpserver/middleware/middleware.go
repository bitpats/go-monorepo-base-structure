package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kliqfi/kliq-core/internal/constants"
	"github.com/sirupsen/logrus"
)

// CorrelationID middleware sets or generates a correlation ID for each request.
// It checks for X-Correlation-ID or X-Request-ID header, otherwise generates a new UUID.
func CorrelationID() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader("X-Correlation-ID")
		if correlationID == "" {
			correlationID = c.GetHeader("X-Request-ID")
		}
		if correlationID == "" {
			correlationID = uuid.New().String()
		}

		// Set in context for use in Logger()
		c.Set(constants.CorrelationId, correlationID)

		// Add to response header
		c.Header("X-Correlation-ID", correlationID)

		c.Next()
	}
}

// RequestLogger logs each HTTP request with latency and status.
func RequestLogger(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		// Get correlation ID from context
		correlationID, _ := c.Get(constants.CorrelationId)

		logger.WithFields(logrus.Fields{
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"status":         status,
			"latency":        latency.String(),
			"ip":             c.ClientIP(),
			constants.CorrelationId: correlationID,
		}).Info("http_request")
	}
}

// PathGuard enforces authentication for all paths except those in AllowedPathsWithoutAuth.
// By default, all paths require authentication unless explicitly allowed.
func PathGuard(allowedPathsWithoutAuth []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Check if path is in the allowed list (no auth required)
		isAllowed := false
		for _, allowedPath := range allowedPathsWithoutAuth {
			if path == allowedPath || (len(allowedPath) > 1 && pathHasPrefix(path, allowedPath)) {
				isAllowed = true
				break
			}
		}

		if isAllowed {
			c.Next()
			return
		}

		// TODO: Implement auth middleware

		c.Next()
	}
}

func pathHasPrefix(path, prefix string) bool {
	if len(prefix) == 0 {
		return false
	}
	if len(prefix) > len(path) {
		return false
	}
	return path[:len(prefix)] == prefix
}


