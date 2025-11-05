package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Users struct {
    ID              uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
    FirebaseUID     *string         `gorm:"type:varchar(255);uniqueIndex" json:"firebaseUid"`
    Email           string         `gorm:"type:varchar(255);not null;uniqueIndex" json:"email"`
    Password        string         `gorm:"type:varchar(255)" json:"password"`
    PasswordDefault string         `gorm:"type:varchar(255)" json:"passwordDefault"`
    IsVerified      bool           `gorm:"default:false" json:"isVerified"`
    NeedsProfile    bool           `gorm:"default:false" json:"needsProfile"`
    Attributes      datatypes.JSON `gorm:"type:jsonb;default:'{}'" json:"attributes"`

    CompanyID *uuid.UUID `gorm:"type:uuid" json:"companyId"`
    Company   *Company   `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"company"`

    CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
