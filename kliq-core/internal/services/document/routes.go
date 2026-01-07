package document

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers Document service HTTP handlers.
// The service should be initialized with its own DB connection and config.
func RegisterRoutes(r *gin.RouterGroup, svc *Service) {
	r.POST("/", func(c *gin.Context) {
		// TODO: implement create document
		db := svc.GetDB()
		logger := svc.GetLogger()
		_ = db
		_ = logger
		c.JSON(http.StatusOK, gin.H{"message": "document created (stub)"})
	})

	r.GET("/:id", func(c *gin.Context) {
		// TODO: implement get document
		db := svc.GetDB()
		logger := svc.GetLogger()
		_ = db
		_ = logger
		c.JSON(http.StatusOK, gin.H{"message": "document fetched (stub)"})
	})
}


