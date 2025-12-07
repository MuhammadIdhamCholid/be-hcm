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

	ShiftName    string    `gorm:"type:varchar(255);not null" json:"shiftName"`
	StartTime    string    `gorm:"type:varchar(10);not null" json:"startTime"`
	EndTime      string    `gorm:"type:varchar(10);not null" json:"endTime"`
	IsNightShift bool      `gorm:"default:false" json:"isNightShift"`

	DayOfWeek datatypes.JSON `gorm:"type:json" json:"dayOfWeek"` 

	AttendanceRuleID uuid.UUID       `gorm:"type:uuid;index" json:"attendanceRuleId"`
	AttendanceRule   *AttendanceRule `gorm:"foreignKey:AttendanceRuleID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"attendanceRule,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`

	EmployeeShifts []EmployeeShift `gorm:"foreignKey:ShiftID" json:"employeeShifts,omitempty"`
}

type AttendanceRule struct {
	ID               uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyProfileID uuid.UUID       `gorm:"type:uuid;not null;index" json:"companyProfileId"`
	CompanyProfile   *CompanyProfile `gorm:"foreignKey:CompanyProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"companyProfile,omitempty"`

	OfficeLatitude  *float64       `json:"officeLatitude"`
	OfficeLongitude *float64       `json:"officeLongitude"`
	RadiusMeters    int            `gorm:"default:100" json:"radiusMeters"`
	AllowedNetworks datatypes.JSON `gorm:"type:json" json:"allowedNetworks"` // ["192.168.1.0/24", "203.0.113.25"]
	MaxLateMinutes  int            `gorm:"default:30" json:"maxLateMinutes"`

	Shifts []Shift `gorm:"foreignKey:AttendanceRuleID" json:"shifts,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
