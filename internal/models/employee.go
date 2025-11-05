package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Employee struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID uuid.UUID `gorm:"type:uuid;not null;index" json:"companyId"`
	Company   Company   `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	UserID *uuid.UUID `gorm:"type:uuid;unique" json:"userId"`
	User   *Users     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user"`

	EmployeeIDCard *string    `gorm:"type:varchar(100);uniqueIndex:uni_employees_employee_id_card"`
	Name           string     `gorm:"type:varchar(255);not null" json:"name"`
	Position       string     `gorm:"type:varchar(255)" json:"position"`
	PhoneNumber    string     `gorm:"type:varchar(50)" json:"phoneNumber"`
	Status         string     `gorm:"type:varchar(50)" json:"status"`
	DateOfJoin     *time.Time `json:"dateOfJoin"`
	Picture        string     `gorm:"type:varchar(255)" json:"picture"`
	// UpdatedBy      *uuid.UUID `gorm:"type:uuid" json:"updatedBy"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}
