package utils

import (
	"fmt"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetOrCreateCompany(tx *gorm.DB, name, phone string) (*models.Company, error) {
	var company models.Company
	if err := tx.Where("name = ?", name).First(&company).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			var revenue *float64

			company = models.Company{
				ID:            uuid.New(),
				Name:          name,
				PhoneNumber:   phone,
				AnnualRevenue: revenue,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			}
			if err := tx.Create(&company).Error; err != nil {
				return nil, fmt.Errorf("failed to create company: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to query company: %w", err)
		}
	}
	return &company, nil
}

func GetOrCreateEmployee(tx *gorm.DB, user models.Users, company models.Company, req dto.CompleteProfileRequest) (*models.Employee, error) {
	var employee models.Employee
	if err := tx.Where("user_id = ?", user.ID).First(&employee).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			role, err := GetOrCreateAdminRole(tx, user, company)
			if err != nil {
				return nil, fmt.Errorf("failed to get or create admin role: %w", err)
			}
			employee = models.Employee{
				ID:             uuid.New(),
				UserID:         &user.ID,
				CompanyID:      company.ID,
				EmployeeIDCard: nil,
				Name:           req.Name,
				PhoneNumber:    req.PhoneNumber,
				Position:       role.Name,
				Status:         "active",
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}
			if err := tx.Create(&employee).Error; err != nil {
				return nil, fmt.Errorf("failed to create employee: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to query employee: %w", err)
		}
	}
	return &employee, nil
}

func GetOrCreateAdminRole(tx *gorm.DB, user models.Users, company models.Company) (*models.Role, error) {
	var role models.Role
	if err := tx.Where("name = ? AND company_id = ?", "admin", company.ID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			role = models.Role{
				ID:        uuid.New(),
				Name:      "admin",
				CompanyID: &company.ID,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			if err := tx.Create(&role).Error; err != nil {
				return nil, fmt.Errorf("failed to create role: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to query role: %w", err)
		}
	}
	return &role, nil
}
