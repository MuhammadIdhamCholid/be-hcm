package models

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null;index:idx_company_role,unique" json:"name"`
	Description string    `gorm:"type:varchar(255)" json:"description"`

	CompanyID *uuid.UUID `gorm:"type:uuid;index:idx_company_role,unique" json:"companyId"`
	Company   Company    `gorm:"foreignKey:CompanyID;constraint;" json:"company"`

	Permissions []Permissions `gorm:"many2many:role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"permissions"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
