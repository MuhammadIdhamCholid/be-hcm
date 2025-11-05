package dto

import (
	"time"

	"github.com/google/uuid"
)

type LeaveRequestError struct {
	Error  string `json:"error"`
	Detail string `json:"detail"`
}

type LeaveRequestFileDTO struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
}

type LeaveRequestCreateDTO struct {
	CompanyID  string             `json:"companyId" binding:"required"`
	EmployeeID string             `json:"employeeId" binding:"required"`
	LeaveType  string                `json:"leaveType" binding:"required,oneof=annual sick unpaid"`
	StartDate  time.Time             `json:"startDate" binding:"required"`
	EndDate    time.Time             `json:"endDate" binding:"required"`
	Reason     string                `json:"reason" binding:"required"`
	Files      []LeaveRequestFileDTO `json:"files,omitempty"`
}

type LeaveRequestReviewDTO struct {
	Status       string    `json:"status" binding:"required,oneof=approved rejected"`
	RejectReason *string   `json:"rejectReason,omitempty"`
	ReviewedBy   string `json:"reviewedBy" binding:"required"`
}

type LeaveRequestResponseDTO struct {
	ID           string             `json:"id"`
	CompanyID    string             `json:"companyId"`
	EmployeeID   string             `json:"employeeId"`
	LeaveType    string                `json:"leaveType"`
	StartDate    time.Time             `json:"startDate"`
	EndDate      time.Time             `json:"endDate"`
	TotalDays    int                   `json:"totalDays"`
	Reason       string                `json:"reason"`
	Status       string                `json:"status"`
	ReviewedBy   *string            `json:"reviewedBy,omitempty"`
	ReviewedAt   *time.Time            `json:"reviewedAt,omitempty"`
	RejectReason *string               `json:"rejectReason,omitempty"`
	Files        []LeaveRequestFileDTO `json:"files,omitempty"`

	LeaveTicketID *uuid.UUID `json:"leaveTicketId,omitempty"`
	TicketUsed    *int       `json:"ticketUsed,omitempty"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
