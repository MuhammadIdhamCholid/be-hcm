package models

import (
	"time"

	"github.com/google/uuid"
)

type Permissions struct {
    ID        uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
    Name      string     `gorm:"type:varchar(255);not null;index:idx_company_perm,unique" json:"name"`
    Action    string     `gorm:"type:varchar(100);not null" json:"action"`
    Resource  string     `gorm:"type:varchar(100);not null" json:"resource"`

    CompanyID *uuid.UUID `gorm:"type:uuid;index:idx_company_perm,unique" json:"companyId"`
    Company   *Company   `gorm:"foreignKey:CompanyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"company"`

    Roles []Role `gorm:"many2many:role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles"`

    CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

