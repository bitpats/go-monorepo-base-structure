package log

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kliqfi/kliq-core/internal/constants"
	"github.com/sirupsen/logrus"
)

// InitializeLogger initializes the global logrus logger with JSON formatting and trace level.
func InitializeLogger() {
	// Log as JSON instead of the default ASCII formatter.
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)

	// Only log the warning severity or above.
	logrus.SetLevel(logrus.TraceLevel)
}

// Logger returns a logrus.Entry with correlation ID from gin context.
// If correlation ID doesn't exist in context, it generates a new UUID.
func Logger(c *gin.Context) *logrus.Entry {
	id, ok := c.Get(constants.CorrelationId)
	if !ok {
		return logrus.WithField(constants.CorrelationId, uuid.New().String())
	}
	return logrus.WithField(constants.CorrelationId, id)
}

