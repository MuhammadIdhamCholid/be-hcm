package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID *uuid.UUID      `gorm:"type:uuid;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"companyProfile,omitempty"`

	FirebaseUID     *string        `gorm:"type:varchar(255);uniqueIndex" json:"firebaseUid"`
	Email           string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Password        string         `gorm:"type:varchar(255);not null" json:"password"`
	PasswordDefault string         `gorm:"type:varchar(255)" json:"passwordDefault"`
	IsVerified      bool           `json:"isVerified"`
	NeedsProfile    bool           `json:"needsProfile"`
	Attributes      datatypes.JSON `gorm:"type:jsonb;default:'{}'" json:"attributes"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`

	Employees []Employee `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"employees,omitempty"`
}
