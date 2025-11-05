package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Notification struct {
	ID             uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	RecipientID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"recipientId"`
	Recipient      *Users     `gorm:"foreignKey:RecipientID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"recipient"`
	SenderID       *uuid.UUID `gorm:"type:uuid;index" json:"senderId,omitempty"`
	Sender         *Users     `gorm:"foreignKey:SenderID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"sender,omitempty"`

	ReferenceTable string     `gorm:"type:varchar(100)" json:"referenceTable,omitempty"`
	ReferenceID    *uuid.UUID `gorm:"type:uuid" json:"referenceId,omitempty"`

	Type    string  `gorm:"type:varchar(50);not null" json:"type"`
	Title   string  `gorm:"type:varchar(255);not null" json:"title"`
	Message string  `gorm:"type:text;not null" json:"message"`
	Reason  *string `gorm:"type:text" json:"reason,omitempty"`

	CompanyID *uuid.UUID `gorm:"type:uuid;index" json:"companyId,omitempty"`
	Company  *Company   `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"company,omitempty"`

	Status  string     `gorm:"type:varchar(20);default:'unread'" json:"status"`
	ReadAt  *time.Time `json:"readAt,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}