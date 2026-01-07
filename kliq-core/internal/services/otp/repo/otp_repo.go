package repo

import (
	"github.com/gin-gonic/gin"
	"github.com/kliqfi/kliq-core/internal/services/otp/domain"
)

type OTPRepo interface {
	Save(c *gin.Context, oTPEntity *domain.OTPEntity) (*domain.OTPEntity, error)
}