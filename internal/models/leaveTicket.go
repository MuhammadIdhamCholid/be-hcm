package models

import (
	"time"

	"github.com/google/uuid"
	// "gorm.io/datatypes"
)

// type LeaveTicket struct {
// 	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

// 	EmployeeID uuid.UUID `gorm:"type:uuid;not null" json:"employeeId"`
// 	Employee   *Employee `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"employee"`

// 	LeaveType   datatypes.JSON `gorm:"type:jsonb;default:'{}'" json:"leaveType"`
// 	Quantity    int            `gorm:"not null;default:5" json:"quantity"` // total tiket cuti yang tersedia
// 	Used        int            `gorm:"default:0" json:"used"`              // jumlah yang sudah dipakai
// 	MaxQuantity int            `gorm:"not null;default:5" json:"maxQuantity"`

// 	CreatedAt time.Time `json:"createdAt"`
// 	UpdatedAt time.Time `json:"updatedAt"`
// }

type LeaveTicket struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	CompanyProfileID uuid.UUID `gorm:"type:uuid;not null" json:"companyProfileId"`
	EmployeeID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uniq_employee_leave_ticket" json:"employeeId"`

	CompanyProfile *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`
	Employee       *Employee       `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"employee,omitempty"`

	LeaveType string `gorm:"type:varchar(50);not null;uniqueIndex:uniq_employee_leave_ticket" json:"leaveType"`

	Year int `gorm:"type:int;not null" json:"year"`

	MaxQuantity int `gorm:"not null;" json:"maxQuantity"`
	Used        int `gorm:"not null;default:0" json:"used"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
