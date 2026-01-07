package domain

import (
	"time"

	"github.com/google/uuid"
)
	
type OTPEntity struct {
	Id                   uuid.UUID                  `gorm:"type:uuid;default:uuid_generate_v4()" json:"id,omitempty"`
	PhoneNumber string `json:"phone_number"`
	OTP string `json:"otp"`
	ExpiresOn time.Time `json:"expires_on"`
	CreatedOn time.Time `json:"created_on"`
	LastUpdatedOn time.Time `json:"last_updated_on"`
} 