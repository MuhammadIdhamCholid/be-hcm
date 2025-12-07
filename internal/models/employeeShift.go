package models

import (
	"time"

	"github.com/google/uuid"
)

type EmployeeShift struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`

	EmployeeID       uuid.UUID `gorm:"type:uuid;index" json:"employeeId"`
	ShiftID          uuid.UUID `gorm:"type:uuid;index" json:"shiftId"`
	CompanyProfileID uuid.UUID `gorm:"type:uuid;index" json:"companyProfileId"`

	StartDate time.Time  `json:"startDate"`        // tanggal shift mulai berlaku
	EndDate   *time.Time `json:"endDate,omitempty"` // null = masih aktif

	IsActive bool `gorm:"default:false" json:"isActive"`

	Employee       *Employee       `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Shift          *Shift          `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`
	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID" json:"companyProfile,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
