package pgimpl

import (
	"github.com/gin-gonic/gin"
	logconf "github.com/kliqfi/kliq-core/internal/log"
	"github.com/kliqfi/kliq-core/internal/services/otp/constants"
	"github.com/kliqfi/kliq-core/internal/services/otp/domain"
	"github.com/kliqfi/kliq-core/internal/services/otp/repo"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type OTPRepoImpl struct {
	db *gorm.DB
}

func NewOTPRepoImpl(db *gorm.DB) repo.OTPRepo {
	return &OTPRepoImpl{
		db: db,
	}
}

func (o *OTPRepoImpl) Save(c *gin.Context, oTPEntity *domain.OTPEntity) (*domain.OTPEntity, error) {
	ctxlog := logconf.Logger(c).WithFields(
		logrus.Fields{
			"service": "OTPServiceRepoImpl",
			"method": "Save",
			"otp_entity": oTPEntity,
		})

	ctxlog.Info("creating otp on db")

	dbc := o.db.Table(constants.OTP_TABLE_NAME).Create(&oTPEntity)
	if dbc.Error != nil {
		ctxlog.Error("error creating otp on db, " + dbc.Error.Error())
		return nil, dbc.Error
	}

	ctxlog.Info("otp created on db")

	return oTPEntity, nil
}