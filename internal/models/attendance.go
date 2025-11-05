package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Attendance struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	EmployeeID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_employee_date_type,priority:1" json:"employeeId"`
	Employee   Employee       `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"employee"`
	CompanyID  uuid.UUID      `gorm:"type:uuid;not null;index" json:"companyId"`
	Company    Company        `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	ShiftID   *uuid.UUID `gorm:"type:uuid;index" json:"shiftId,omitempty"`
	ShiftName *string    `gorm:"type:varchar(100)" json:"shiftName,omitempty"`

	Date  time.Time `gorm:"type:date;not null;uniqueIndex:idx_employee_date_type,priority:2" json:"date"`
	Type  string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_employee_date_type,priority:3"` // checkin / checkout
	Status string   `gorm:"type:varchar(20);default:'present'" json:"status"`

	Notes     string         `gorm:"type:text" json:"notes,omitempty"`
	Latitude  *float64       `json:"latitude,omitempty"`
	Longitude *float64       `json:"longitude,omitempty"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}
