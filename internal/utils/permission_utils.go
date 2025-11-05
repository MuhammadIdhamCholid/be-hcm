package utils

import (
	"fmt"
	"hcmosi-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedAdminPermission(tx *gorm.DB, companyID uuid.UUID) error {
	perm := models.Permissions{
		ID:        uuid.New(),
		Name:      "all:all",
		Action:    "*",
		Resource:  "*",
		CompanyID: &companyID,
	}

	if err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "company_id"}, {Name: "name"}},
		DoNothing: true,
	}).Create(&perm).Error; err != nil {
		return fmt.Errorf("seed admin permission: %w", err)
	}
	return nil
}

func SeedDefaultPermissions(tx *gorm.DB, companyID uuid.UUID) error {
	defaults := []models.Permissions{
		{ID: uuid.New(), Name: "dashboard:read", Action: "read", Resource: "dashboard", CompanyID: &companyID},
		// Employee
		{ID: uuid.New(), Name: "employee-management:create", Action: "create", Resource: "employee-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "employee-management:read", Action: "read", Resource: "employee-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "employee-management:update", Action: "update", Resource: "employee-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "employee-management:delete", Action: "delete", Resource: "employee-management", CompanyID: &companyID},
		// Role Permission Management
		{ID: uuid.New(), Name: "role-permission-management:create", Action: "create", Resource: "role-permission-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "role-permission-management:read", Action: "read", Resource: "role-permission-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "role-permission-management:update", Action: "update", Resource: "role-permission-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "role-permission-management:delete", Action: "delete", Resource: "role-permission-management", CompanyID: &companyID},
		// Company
		{ID: uuid.New(), Name: "company-management:read", Action: "read", Resource: "company-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "company-management:create", Action: "create", Resource: "company-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "company-management:update", Action: "update", Resource: "company-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "company-management:delete", Action: "delete", Resource: "company-management", CompanyID: &companyID},
		// Attendance
		{ID: uuid.New(), Name: "attendance:read", Action: "read", Resource: "attendance", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance:create", Action: "create", Resource: "attendance", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance:delete", Action: "delete", Resource: "attendance", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance:update", Action: "update", Resource: "attendance", CompanyID: &companyID},
		// Attendance Management
		{ID: uuid.New(), Name: "attendance-management:read", Action: "read", Resource: "attendance-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance-management:create", Action: "create", Resource: "attendance-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance-management:delete", Action: "delete", Resource: "attendance-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "attendance-management:update", Action: "update", Resource: "attendance-management", CompanyID: &companyID},
		// Work Leave
		{ID: uuid.New(), Name: "work-leave:read", Action: "read", Resource: "work-leave", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave:create", Action: "create", Resource: "work-leave", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave:delete", Action: "delete", Resource: "work-leave", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave:update", Action: "update", Resource: "work-leave", CompanyID: &companyID},
		// Work Leave Management
		{ID: uuid.New(), Name: "work-leave-management:read", Action: "read", Resource: "work-leave-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave-management:create", Action: "create", Resource: "work-leave-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave-management:delete", Action: "delete", Resource: "work-leave-management", CompanyID: &companyID},
		{ID: uuid.New(), Name: "work-leave-management:update", Action: "update", Resource: "work-leave-management", CompanyID: &companyID},
		// Notification
		{ID: uuid.New(), Name: "notification:read", Action: "read", Resource: "notification", CompanyID: &companyID},
		{ID: uuid.New(), Name: "notification:create", Action: "create", Resource: "notification", CompanyID: &companyID},
		{ID: uuid.New(), Name: "notification:delete", Action: "delete", Resource: "notification", CompanyID: &companyID},
		{ID: uuid.New(), Name: "notification:update", Action: "update", Resource: "notification", CompanyID: &companyID}, 
	}

	for i := range defaults {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "company_id"}, {Name: "name"}},
			DoNothing: true,
		}).Create(&defaults[i]).Error; err != nil {
			return fmt.Errorf("seed permission %s: %w", defaults[i].Name, err)
		}
	}
	return nil
}
