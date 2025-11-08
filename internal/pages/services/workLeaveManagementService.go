package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/config"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkLeaveManagementServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	AutoCompleteFinishedLeaves() error
	ApproveOrRejectWorkLeave(approverID, workLeaveID, companyProfileID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error)
	DataWorkLeave(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataWorkLeave, error)
	DetailWorkLeave(ctx context.Context, companyProfileID, workLeaveID uuid.UUID) (*dto.WorkLeavePayload, error)
}

type WorkLeaveManagementService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewWorkLeaveManagementService(db *gorm.DB, cfg *config.Config) WorkLeaveManagementServiceInterface {
	return &WorkLeaveManagementService{
		DB:  db,
		Cfg: cfg,
	}
}

func (s *WorkLeaveManagementService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func (s *WorkLeaveManagementService) AutoCompleteFinishedLeaves() error {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var workLeaves []models.WorkLeave

		if err := tx.
			Where("status = ? AND end_date < ?", "approved", now).
			Find(&workLeaves).Error; err != nil {
			return fmt.Errorf("failed to fetch approved leaves: %w", err)
		}

		for _, leave := range workLeaves {
			leave.Status = "Completed"
			leave.UpdatedAt = now

			if err := tx.Save(&leave).Error; err != nil {
				return fmt.Errorf("failed to update leave %s: %w", leave.ID, err)
			}

			var approverID uuid.UUID
			if leave.ApprovedBy != nil {
				approverID = *leave.ApprovedBy
			} else {
				approverID = uuid.Nil
			}

			if err := s.LogAction(
				tx,
				approverID,
				leave.CompanyProfileID,
				fmt.Sprintf("Auto-completed leave %s for employee %s", leave.LeaveTicket.LeaveType, leave.EmployeeID),
				"system",
			); err != nil {
				return fmt.Errorf("failed to log auto-complete: %w", err)
			}
		}

		return nil
	})
}

func (s *WorkLeaveManagementService) ApproveOrRejectWorkLeave(userID, workLeaveID, companyProfileID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error) {
	var resp *dto.WorkLeavePayload

	if req.Status != "approved" && req.Status != "rejected" {
		return nil, fmt.Errorf("invalid status, must be 'approved' or 'rejected'")
	}

	if req.Status == "rejected" && req.Notes == "" {
		return nil, fmt.Errorf("notes is required when rejecting leave")
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var workLeave models.WorkLeave
		if err := tx.Preload("LeaveTicket").Preload("Employee").
			First(&workLeave, "id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("work leave not found")
			}
			return fmt.Errorf("failed to fetch work leave: %w", err)
		}

		var approver models.Employee
		if err := tx.Where("user_id = ?", userID).First(&approver).Error; err != nil {
			return fmt.Errorf("approver not found in employees table: %w", err)
		}

		workLeave.Status = req.Status
		workLeave.ApprovedBy = &approver.ID
		workLeave.UpdatedAt = now

		if req.Status == "Approved" {
			if now.After(workLeave.EndDate) {
				workLeave.Status = "Completed"
			}

			year := workLeave.StartDate.Year()
			var tickets []models.LeaveTicket
			if err := tx.Where("employee_id = ? AND year = ?", workLeave.EmployeeID, year).Find(&tickets).Error; err != nil {
				return fmt.Errorf("failed to fetch leave tickets: %w", err)
			}

			for _, ticket := range tickets {
				if ticket.Used < ticket.MaxQuantity {
					ticket.Used += 1
					if err := tx.Save(&ticket).Error; err != nil {
						return fmt.Errorf("failed to update leave ticket %s: %w", ticket.ID.String(), err)
					}
				}
			}
		}

		if err := tx.Save(&workLeave).Error; err != nil {
			return fmt.Errorf("failed to update work leave: %w", err)
		}

		actionMsg := fmt.Sprintf("%s work leave (%s) for %s", req.Status, workLeave.Type, workLeave.Reason)
		if req.Status == "rejected" {
			actionMsg += fmt.Sprintf(" with notes: %s", req.Notes)
		}
		if err := s.LogAction(tx, userID, companyProfileID, actionMsg, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var presignedURL *string
		if workLeave.Files != "" {
			url, err := utils.GeneratePresignedURL(context.Background(), workLeave.Files, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file: %w", err)
			}
			presignedURL = &url
		}

		resp = &dto.WorkLeavePayload{
			ID:               workLeave.ID.String(),
			EmployeeID:       workLeave.EmployeeID.String(),
			CompanyProfileID: workLeave.CompanyProfileID.String(),
			EmployeeName:     workLeave.Employee.FullName,
			StartDate:        workLeave.StartDate.Format("02 January 2006"),
			EndDate:          workLeave.EndDate.Format("02 January 2006"),
			LeaveType:        workLeave.Type,
			Used:             workLeave.LeaveTicket.Used,
			MaxQuantity:      workLeave.LeaveTicket.MaxQuantity,
			TotalDay:         workLeave.TotalDay,
			Reason:           workLeave.Reason,
			Status:           workLeave.Status,
			ApprovedByName:   approver.FullName,
			IsAutoGenerated:  workLeave.IsAutoGenerated,
			Files:            *presignedURL,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *WorkLeaveManagementService) DataWorkLeave(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataWorkLeave, error) {
	var workLeaves []models.WorkLeave

	if err := s.DB.
		Preload("LeaveTicket").
		Preload("Employee").
		Preload("Approver").
		Where("company_profile_id = ?", companyProfileID).
		Order("created_at DESC").
		Find(&workLeaves).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch work leaves: %w", err)
	}

	var data []dto.WorkLeavePayload

	for _, wl := range workLeaves {
		var fileURL string
		if wl.Files != "" {
			url, err := utils.GeneratePresignedURL(context.Background(), wl.Files, 24*time.Hour)
			if err != nil {
				return nil, fmt.Errorf("failed to generate presigned URL for file: %w", err)
			}
			fileURL = url
		}

		var approvedByName string
		if wl.Approver != nil {
			approvedByName = wl.Approver.FullName
		}

		var used, maxQty int
		if wl.LeaveTicket != nil {
			used = wl.LeaveTicket.Used
			maxQty = wl.LeaveTicket.MaxQuantity
		}

		data = append(data, dto.WorkLeavePayload{
			ID:               wl.ID.String(),
			EmployeeID:       wl.EmployeeID.String(),
			CompanyProfileID: wl.CompanyProfileID.String(),
			EmployeeName:     wl.Employee.FullName,
			LeaveType:        wl.Type,
			StartDate:        wl.StartDate.Format("02 January 2006"),
			EndDate:          wl.EndDate.Format("02 January 2006"),
			Used:             used,
			MaxQuantity:      maxQty,
			TotalDay:         wl.TotalDay,
			Reason:           wl.Reason,
			Status:           wl.Status,
			ApprovedByName:   approvedByName,
			IsAutoGenerated:  wl.IsAutoGenerated,
			Files:            fileURL,
		})
	}

	resp := &dto.DataWorkLeave{
		Count: len(data),
		Data:  data,
	}

	return resp, nil
}

func (s *WorkLeaveManagementService) DetailWorkLeave(ctx context.Context, companyProfileID, workLeaveID uuid.UUID) (*dto.WorkLeavePayload, error) {
	var wl models.WorkLeave

	if err := s.DB.
		Preload("LeaveTicket").
		Preload("Employee").
		Preload("Approver").
		Where("id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).
		First(&wl).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("work leave not found")
		}
		return nil, fmt.Errorf("failed to fetch work leave detail: %w", err)
	}

	var fileURL string
	if wl.Files != "" {
		url, err := utils.GeneratePresignedURL(context.Background(), wl.Files, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("failed to generate presigned URL for file: %w", err)
		}
		fileURL = url
	}

	var approvedByName string
	if wl.Approver != nil {
		approvedByName = wl.Approver.FullName
	}

	var used, maxQty int
	if wl.LeaveTicket != nil {
		used = wl.LeaveTicket.Used
		maxQty = wl.LeaveTicket.MaxQuantity
	}

	payload := dto.WorkLeavePayload{
		ID:               wl.ID.String(),
		EmployeeID:       wl.EmployeeID.String(),
		CompanyProfileID: wl.CompanyProfileID.String(),
		EmployeeName:     wl.Employee.FullName,
		LeaveType:        wl.Type,
		StartDate:        wl.StartDate.Format("02 January 2006"),
		EndDate:          wl.EndDate.Format("02 January 2006"),
		Used:             used,
		MaxQuantity:      maxQty,
		TotalDay:         wl.TotalDay,
		Reason:           wl.Reason,
		Status:           wl.Status,
		ApprovedByName:   approvedByName,
		IsAutoGenerated:  wl.IsAutoGenerated,
		Files:            fileURL,
	}

	return &payload, nil
}
