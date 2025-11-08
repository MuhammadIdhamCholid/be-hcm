package models

import (
	"time"

	"github.com/google/uuid"
)

type EmployeeShift struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	EmployeeID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uniq_employee_shift_company" json:"employeeId"`
	ShiftID          uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uniq_employee_shift_company" json:"shiftId"`
	CompanyProfileID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uniq_employee_shift_company" json:"companyProfileId"`

	Employee       *Employee       `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"employee,omitempty"`
	Shift          *Shift          `gorm:"foreignKey:ShiftID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"shift,omitempty"`
	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	IsActive  bool      `gorm:"default:true" json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
