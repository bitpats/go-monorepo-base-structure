package otp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	otpservice "github.com/kliqfi/kliq-core/internal/services/otp"
)

// RegisterRoutes registers OTP service HTTP handlers.
// The service should be initialized with its own DB connection and config.
func RegisterRoutes(r *gin.RouterGroup, svc *otpservice.Service) {
	r.POST("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
	})
}


