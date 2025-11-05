package dto

import (
	"time"

	"github.com/google/uuid"
)

type NotificationError struct {
	Error    string `json:"error"`
	Detail string `json:"detail"`
}

type NotificationCreateDTO struct {
	RecipientID    uuid.UUID  `json:"recipientId" binding:"required"`
	SenderID       *uuid.UUID `json:"senderId,omitempty"`
	ReferenceTable string     `json:"referenceTable,omitempty"`
	ReferenceID    *uuid.UUID `json:"referenceId,omitempty"`
	Type           string     `json:"type" binding:"required"`
	Title          string     `json:"title" binding:"required"`
	Message        string     `json:"message" binding:"required"`
	Reason         *string    `json:"reason,omitempty"`
	CompanyID      *uuid.UUID `json:"companyId,omitempty"`
}

type NotificationUpdateDTO struct {
	Status string     `json:"status" binding:"required,oneof=unread read"`
	ReadAt *time.Time `json:"readAt,omitempty"`
}

type NotificationResponseDTO struct {
	ID             uuid.UUID  `json:"id"`
	RecipientID    uuid.UUID  `json:"recipientId"`
	SenderID       *uuid.UUID `json:"senderId,omitempty"`
	ReferenceTable string     `json:"referenceTable,omitempty"`
	ReferenceID    *uuid.UUID `json:"referenceId,omitempty"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	Message        string     `json:"message"`
	Reason         *string    `json:"reason,omitempty"`
	CompanyID      *uuid.UUID `json:"companyId,omitempty"`
	Status         string     `json:"status"`
	ReadAt         *time.Time `json:"readAt,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}
