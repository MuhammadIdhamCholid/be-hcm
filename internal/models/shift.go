package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Shift struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	ShiftName    string `gorm:"type:varchar(255);not null" json:"shiftName"`
	StartTime    string `gorm:"type:varchar(5);not null" json:"startTime"` // format "HH:mm"
	EndTime      string `gorm:"type:varchar(5);not null" json:"endTime"`   // format "HH:mm"`
	IsNightShift bool   `gorm:"default:false" json:"isNightShift"`

	// Hari-hari kerja shift ini (0=Sunday .. 6=Saturday)
	DayOfWeek datatypes.JSON `gorm:"type:json" json:"dayOfWeek"` // contoh: [1,2,3,4,5]

	// Attendance rules
	OfficeLatitude  *float64       `json:"officeLatitude"`
	OfficeLongitude *float64       `json:"officeLongitude"`
	RadiusMeters    int            `gorm:"default:100" json:"radiusMeters"`
	AllowedNetworks datatypes.JSON `gorm:"type:json" json:"allowedNetworks"` // ["192.168.1.0/24", "203.0.113.25"]
	MaxLateMinutes  int            `gorm:"default:30" json:"maxLateMinutes"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	// Relasi
	EmployeeShifts []EmployeeShift `gorm:"foreignKey:ShiftID" json:"employeeShifts,omitempty"`
}

