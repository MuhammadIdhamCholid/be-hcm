package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DepartmentServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	CreateDepartment(userID, employeID, companyProfileID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error)
	UpdateDepartment(userID, employeeID, companyProfileID, departmentID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error)
	DeleteDepartment(userID, employeeID, companyID, departmentID uuid.UUID, ipAddress string) error
	DataDepartment(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataDepartment, error)
}

type DepartmentService struct {
	DB *gorm.DB
}

func NewDepartmentService(db *gorm.DB) DepartmentServiceInterface {
	return &DepartmentService{
		DB: db,
	}
}

func (s *DepartmentService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: &companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *DepartmentService) CreateDepartment(userID, employeID, companyProfileID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error) {
	var resp *dto.DepartmentPayload

	if req.Name == "" {
		return nil, fmt.Errorf("department name is required")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.Department
		if err := tx.Where("name = ? AND company_profile_id = ?", req.Name, companyProfileID).First(&existing).Error; err == nil {
			return fmt.Errorf("department with name '%s' already exists", req.Name)
		} else if err != gorm.ErrRecordNotFound {
			return fmt.Errorf("failed to check for existing department: %w", err)
		}

		department := models.Department{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			Name:             req.Name,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if err := tx.Create(&department).Error; err != nil {
			return fmt.Errorf("failed to create department: %w", err)
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, userID, companyProfileID, "create department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.DepartmentPayload{
			ID:   department.ID.String(),
			Name: department.Name,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *DepartmentService) UpdateDepartment(userID, employeeID, companyProfileID, departmentID uuid.UUID, req dto.DepartmentRequest, ipAddress string) (*dto.DepartmentPayload, error) {
	var resp *dto.DepartmentPayload

	if req.Name == "" {
		return nil, fmt.Errorf("department name is required")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var department models.Department
		if err := tx.Where("id = ? AND company_profile_id = ?", departmentID, companyProfileID).First(&department).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("department not found")
			}
			return fmt.Errorf("failed to fetch department: %w", err)
		}

		var existing models.Department
		if err := tx.Where("name = ? AND company_profile_id = ? AND id <> ?", req.Name, companyProfileID, departmentID).
			First(&existing).Error; err == nil {
			return fmt.Errorf("department with name '%s' already exists", req.Name)
		} else if err != gorm.ErrRecordNotFound {
			return fmt.Errorf("failed to check for existing department: %w", err)
		}

		department.Name = req.Name
		department.UpdatedAt = time.Now()

		if err := tx.Save(&department).Error; err != nil {
			return fmt.Errorf("failed to update department: %w", err)
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, userID, companyProfileID, "update department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.DepartmentPayload{
			ID:   department.ID.String(),
			Name: department.Name,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *DepartmentService) DeleteDepartment(userID, employeeID, companyID, departmentID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var department models.Department
		if err := tx.Where("id = ? AND company_profile_id = ?", departmentID, companyID).First(&department).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("department not found")
			}
			return fmt.Errorf("failed to fetch department: %w", err)
		}

		if err := tx.Delete(&department).Error; err != nil {
			return fmt.Errorf("failed to delete department: %w", err)
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, userID, companyID, "delete department", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *DepartmentService) DataDepartment(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataDepartment, error) {
	var departments []models.Department

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at ASC").
		Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch departments: %w", err)
	}

	if len(departments) == 0 {
		return &dto.DataDepartment{
			Count: 0,
			Data:  []dto.DepartmentPayload{},
		}, nil
	}

	deptPayloads := make([]dto.DepartmentPayload, 0, len(departments))
	for _, d := range departments {
		deptPayloads = append(deptPayloads, dto.DepartmentPayload{
			ID:   d.ID.String(),
			Name: d.Name,
		})
	}

	return &dto.DataDepartment{
		Count: len(departments),
		Data:  deptPayloads,
	}, nil
}
