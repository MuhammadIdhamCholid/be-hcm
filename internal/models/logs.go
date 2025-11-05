package models

import (
	"github.com/google/uuid"
	"time"
)

type Logs struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	CompanyID uuid.UUID `gorm:"type:uuid;not null" json:"companyId"`
	Action    string    `gorm:"type:varchar(255);not null" json:"action"`
	Timestamp time.Time `gorm:"not null" json:"timestamp"`
}