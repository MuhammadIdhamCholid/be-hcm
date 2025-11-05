package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type LeaveRequest struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID uuid.UUID `gorm:"type:uuid;not null;index" json:"companyId"`
	Company   Company   `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"company"`

	EmployeeID uuid.UUID `gorm:"type:uuid;not null;index" json:"employeeId"`
	Employee   Employee  `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"employee"`

	LeaveType    string     `gorm:"type:varchar(50);not null" json:"leaveType"` // contoh: annual, sick, unpaid
	StartDate    time.Time  `gorm:"not null" json:"startDate"`
	EndDate      time.Time  `gorm:"not null" json:"endDate"`
	TotalDays    int        `gorm:"not null" json:"totalDays"`
	Reason       string     `gorm:"type:text" json:"reason"`
	Status       string     `gorm:"type:varchar(20);default:'pending'" json:"status"` // pending, approved, rejected
	ReviewedBy   *uuid.UUID `gorm:"type:uuid" json:"reviewedBy,omitempty"`
	Reviewer     *Users     `gorm:"foreignKey:ReviewedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"reviewer,omitempty"`
	ReviewedAt   *time.Time `json:"reviewedAt,omitempty"`
	RejectReason *string    `gorm:"type:text" json:"rejectReason,omitempty"`

	Files datatypes.JSON `gorm:"type:jsonb;default:'{}'" json:"files,omitempty"`

	LeaveTicketID *uuid.UUID   `gorm:"type:uuid;index" json:"leaveTicketId,omitempty"`
	LeaveTicket   *LeaveTicket `gorm:"foreignKey:LeaveTicketID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"leaveTicket,omitempty"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

type LeaveTicket struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EmployeeID uuid.UUID `gorm:"type:uuid;not null;index" json:"employeeId"`
	Employee   Employee  `gorm:"foreignKey:EmployeeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"employee"`

	LeaveType   datatypes.JSON `gorm:"type:jsonb;default:'[\"annual\",\"sick\",\"unpaid\"]'" json:"leaveType"` 
	Quantity    int            `gorm:"not null;default:5" json:"quantity"`       // total tiket cuti yang tersedia
	Used        int            `gorm:"default:0" json:"used"`                    // jumlah yang sudah dipakai
	MaxQuantity int            `gorm:"not null;default:5" json:"maxQuantity"`   // maksimum tiket per bulan

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}
