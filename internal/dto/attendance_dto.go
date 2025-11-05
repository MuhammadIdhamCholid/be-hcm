package dto

import (
	"time"

	"github.com/google/uuid"
)

type AttendanceError struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

type AttendanceDTO struct {
	ID         uuid.UUID  `json:"id"`
	EmployeeID uuid.UUID  `json:"employeeId"`
	CompanyID  uuid.UUID  `json:"companyId"`
	ShiftID    *uuid.UUID `json:"shiftId,omitempty"`
	ShiftName  *string    `json:"shiftName,omitempty"`

	Date   time.Time `json:"date"`
	Type   string    `json:"type"`   // checkin / checkout
	Status string    `json:"status"` // present, izin, sakit, dll

	Notes              string    `json:"notes,omitempty"`
	Latitude           *float64  `json:"latitude,omitempty"`
	Longitude          *float64  `json:"longitude,omitempty"`
	DistanceFromOffice *float64  `json:"distanceFromOffice,omitempty"`
	DeviceInfo         *string   `json:"deviceInfo,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AttendanceResponse struct {
	Total       int             `json:"total"`
	Attendances []AttendanceDTO `json:"attendances"`
}

type CheckInRequest struct {
	UserID     uuid.UUID  `json:"userId"`
	EmployeeID uuid.UUID  `json:"employeeId"`
	CompanyID  uuid.UUID  `json:"companyId" validate:"required"`
	ShiftID    *uuid.UUID `json:"shiftId,omitempty"`
	Latitude   *float64   `json:"latitude,omitempty"`
	Longitude  *float64   `json:"longitude,omitempty"`
	Notes      string     `json:"notes,omitempty"`
	DeviceInfo *string    `json:"deviceInfo,omitempty"`
	Timestamp  *time.Time `json:"timestamp,omitempty"`
}

type CheckOutRequest struct {
	UserID     uuid.UUID  `json:"userId"`
	EmployeeID uuid.UUID  `json:"employeeId"`
	CompanyID  uuid.UUID  `json:"companyId" validate:"required"`
	ShiftID    *uuid.UUID `json:"shiftId,omitempty"`
	Latitude   *float64   `json:"latitude,omitempty"`
	Longitude  *float64   `json:"longitude,omitempty"`
	Notes      string     `json:"notes,omitempty"`
	DeviceInfo *string    `json:"deviceInfo,omitempty"`
	Timestamp  *time.Time `json:"timestamp,omitempty"`
}

type AttendanceStatusUpdateRequest struct {
	UserID     uuid.UUID `json:"userId"`
	EmployeeID uuid.UUID `json:"employeeId"`
	CompanyID  uuid.UUID `json:"companyId" validate:"required"`
	Date       time.Time `json:"date" validate:"required"`
	Type       string    `json:"type" validate:"required"`   // checkin / checkout
	Status     string    `json:"status" validate:"required"`
	Notes      string    `json:"notes,omitempty"`
}
