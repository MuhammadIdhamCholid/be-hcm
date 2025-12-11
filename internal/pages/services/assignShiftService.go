package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AssignShiftServiceInterface interface {
	AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	SwitchShiftForEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.SwitchShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	RemoveEmployeeFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.RemoveShiftRequest, ipAddress string) (*dto.AssignShiftData, error)
	GetAllShiftAssignments(ctx context.Context, companyProfileID uuid.UUID) (*dto.AssignShiftData, error)
}

type AssignShiftService struct {
	DB *gorm.DB
}

func NewAssignShiftService(db *gorm.DB) AssignShiftServiceInterface {
	return &AssignShiftService{
		DB: db,
	}
}

func (s *AssignShiftService) AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()

	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		// Parse shift ID
		shiftID, err := uuid.Parse(req.ShiftID)
		if err != nil {
			return fmt.Errorf("invalid shift ID: %w", err)
		}

		// Check shift exists
		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return err
		}

		// Parse employees
		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		// Fetch employees
		var employees []models.Employee
		if err := tx.
			Where("id IN (?) AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		// Assign only (no switching)
		for _, emp := range employees {

			newAssign := models.ShiftAssignment{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          shift.ID,
				CompanyProfileID: companyProfileID,
				IsActive:         true, // tetap true sebagai assignment baru
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&newAssign).Error; err != nil {
				return fmt.Errorf("failed to create assignment for %s: %w", emp.FullName, err)
			}

			// Picture URL (optional)
			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			// Map to DTO
			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              newAssign.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         shift.ID.String(),
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       shift.ShiftName,
				IsActive:        true,
			})
		}

		// Log
		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Assigned shift '%s' to %d employees", shift.ShiftName, len(employees)),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) SwitchShiftForEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.SwitchShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()
	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		// Parse IDs
		fromShiftID, err := uuid.Parse(req.FromShiftID)
		if err != nil {
			return fmt.Errorf("invalid fromShiftID: %w", err)
		}

		toShiftID, err := uuid.Parse(req.ToShiftID)
		if err != nil {
			return fmt.Errorf("invalid toShiftID: %w", err)
		}

		if fromShiftID == toShiftID {
			return fmt.Errorf("fromShiftID and toShiftID cannot be the same")
		}

		// Validate shifts
		var fromShift, toShift models.Shift

		if err := tx.Where("id = ? AND company_profile_id = ?", fromShiftID, companyProfileID).
			First(&fromShift).Error; err != nil {
			return fmt.Errorf("source shift not found")
		}

		if err := tx.Where("id = ? AND company_profile_id = ?", toShiftID, companyProfileID).
			First(&toShift).Error; err != nil {
			return fmt.Errorf("target shift not found")
		}

		// Parse employee IDs
		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		// Fetch employees
		var employees []models.Employee
		if err := tx.
			Where("id IN (?) AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		// Process switching
		for _, emp := range employees {

			// Pastikan employee memang berasal dari fromShiftID
			var activeOldAssign models.ShiftAssignment
			err := tx.
				Where(`employee_id = ? AND company_profile_id = ? AND shift_id = ? AND is_active = TRUE`,
					emp.ID, companyProfileID, fromShiftID).
				First(&activeOldAssign).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("employee %s is not assigned to the source shift", emp.FullName)
				}
				return err
			}

			// Nonaktifkan assignment lama
			if err := tx.Model(&models.ShiftAssignment{}).
				Where(`id = ?`, activeOldAssign.ID).
				Updates(map[string]any{
					"is_active":  false,
					"updated_at": now,
				}).Error; err != nil {

				return fmt.Errorf("failed to deactivate old shift for %s: %w", emp.FullName, err)
			}

			// Create new assignment with ToShiftID
			newAssign := models.ShiftAssignment{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          toShiftID,
				CompanyProfileID: companyProfileID,
				IsActive:         true,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&newAssign).Error; err != nil {
				return fmt.Errorf("failed to assign new shift for %s: %w", emp.FullName, err)
			}

			// Update employee.shift_id (optional)
			if err := tx.Model(&models.Employee{}).
				Where("id = ?", emp.ID).
				Update("shift_id", toShiftID).Error; err != nil {

				return fmt.Errorf("failed to update employee shift for %s: %w", emp.FullName, err)
			}

			// Picture URL
			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			// Output DTO
			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              newAssign.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         toShiftID.String(),
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       toShift.ShiftName,
				IsActive:        true,
			})
		}

		// Logging
		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Switched shift from '%s' to '%s' for %d employees",
				fromShift.ShiftName,
				toShift.ShiftName,
				len(employees),
			),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) RemoveEmployeeFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.RemoveShiftRequest, ipAddress string) (*dto.AssignShiftData, error) {

	now := time.Now()

	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		// Parse employee IDs
		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		// Fetch employees
		var employees []models.Employee
		if err := tx.Where("id IN ? AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {

			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		for _, emp := range employees {

			// Fetch active shift assignment with preload shift
			var active models.ShiftAssignment
			err := tx.
				Preload("Shift").
				Where("employee_id = ? AND company_profile_id = ? AND is_active = TRUE",
					emp.ID, companyProfileID).
				First(&active).Error

			// No active shift → return info entry
			if errors.Is(err, gorm.ErrRecordNotFound) {
				result.Data = append(result.Data, dto.AssignShiftInfo{
					ID:           "",
					EmployeeID:   emp.ID.String(),
					EmployeeName: emp.FullName,
					ShiftName:    "",
					IsActive:     false,
				})
				continue
			}

			if err != nil {
				return fmt.Errorf("failed to fetch active shift for %s: %w", emp.FullName, err)
			}

			// Deactivate assignment
			if err := tx.Model(&models.ShiftAssignment{}).
				Where("id = ?", active.ID).
				Updates(map[string]any{
					"is_active":  false,
					"end_date":   now,
					"updated_at": now,
				}).Error; err != nil {

				return fmt.Errorf("failed to deactivate shift for %s: %w", emp.FullName, err)
			}

			// Clear employee shift field
			if err := tx.Model(&models.Employee{}).
				Where("id = ?", emp.ID).
				Update("shift_id", nil).Error; err != nil {

				return fmt.Errorf("failed to clear shift for %s: %w", emp.FullName, err)
			}

			// Picture URL
			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			// Build DTO safely
			shiftName := ""
			shiftID := ""
			if active.Shift != nil {
				shiftName = active.Shift.ShiftName
				shiftID = active.ShiftID.String()
			}

			result.Data = append(result.Data, dto.AssignShiftInfo{
				ID:              active.ID.String(),
				EmployeeID:      emp.ID.String(),
				ShiftID:         shiftID,
				EmployeeName:    emp.FullName,
				EmployeePicture: pictureURL,
				ShiftName:       shiftName,
				IsActive:        false,
			})
		}

		// Logging
		if err := utils.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Removed shift assignment from %d employees", len(employees)),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	result.Count = len(result.Data)
	return &result, nil
}

func (s *AssignShiftService) GetAllShiftAssignments(ctx context.Context, companyProfileID uuid.UUID) (*dto.AssignShiftData, error) {

	result := dto.AssignShiftData{
		Data: []dto.AssignShiftInfo{},
	}

	var assignments []models.ShiftAssignment

	err := s.DB.
		Preload("Employee").
		Preload("Shift").
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at DESC").
		Find(&assignments).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch shift assignments: %w", err)
	}

	var total int64
	s.DB.Model(&models.ShiftAssignment{}).
		Where("company_profile_id = ?", companyProfileID).
		Count(&total)

	for _, a := range assignments {

		pictureURL := ""
		if a.Employee != nil && a.Employee.Picture != nil {
			if url, err := utils.GeneratePresignedURL(ctx, *a.Employee.Picture, 15*time.Minute); err == nil {
				pictureURL = url
			}
		}

		result.Data = append(result.Data, dto.AssignShiftInfo{
			ID:              a.ID.String(),
			EmployeeID:      a.EmployeeID.String(),
			ShiftID:         a.ShiftID.String(),
			EmployeeName:    a.Employee.FullName,
			EmployeePicture: pictureURL,
			ShiftName:       a.Shift.ShiftName,
			IsActive:        a.IsActive,
		})
	}

	result.Count = int(total)
	return &result, nil
}
