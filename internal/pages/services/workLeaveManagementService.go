package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/config"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkLeaveManagementServiceInterface interface {
	AutoCompleteFinishedLeaves() error
	ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error)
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

			if err := utils.LogAction(
				tx,
				approverID,
				leave.CompanyProfileID,
				fmt.Sprintf("Auto-completed leave for employee %s", leave.EmployeeID),
				"system",
			); err != nil {
				return fmt.Errorf("failed to log auto-complete: %w", err)
			}
		}

		return nil
	})
}

func (s *WorkLeaveManagementService) ApproveWorkLeave(userID, employeeID, companyProfileID, workLeaveID uuid.UUID, req dto.ApproveWorkLeaveRequest, ipAddress string) (*dto.WorkLeavePayload, error) {

	tx := s.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if req.Status != "approved" && req.Status != "rejected" {
		tx.Rollback()
		return nil, fmt.Errorf("invalid status: %s", req.Status)
	}

	var workLeave models.WorkLeave
	if err := tx.Where("id = ? AND company_profile_id = ?", workLeaveID, companyProfileID).
		First(&workLeave).Error; err != nil {

		tx.Rollback()
		return nil, fmt.Errorf("work leave not found for id=%s company=%s: %w",
			workLeaveID, companyProfileID, err)
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	workLeave.Status = req.Status
	year := workLeave.StartDate.Year()

	// ======================================================
	// 🔥 FIX PENTING — ambil approver employee dari user_id
	// ======================================================
	var approver models.Employee
	if err := tx.Where("user_id = ?", userID).First(&approver).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("approver employee not found: %w", err)
	}

	workLeave.ApprovedBy = &approver.ID
	// ======================================================

	var leaveBalance models.LeaveBalance

	if req.Status == "approved" {

		if now.After(workLeave.EndDate) {
			workLeave.Status = "completed"
		}

		if err := tx.Where("employee_id = ? AND year = ?", workLeave.EmployeeID, year).
			First(&leaveBalance).Error; err != nil {

			tx.Rollback()
			return nil, fmt.Errorf("leave balance not found: %w", err)
		}

		if leaveBalance.Used >= leaveBalance.MaxQuantity {
			tx.Rollback()
			return nil, fmt.Errorf("leave balance exhausted")
		}

		leaveBalance.Used++
		leaveBalance.MaxQuantity--

		if err := tx.Save(&leaveBalance).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed updating leave balance: %w", err)
		}
	}

	if err := tx.Save(&workLeave).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update work leave: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	_ = s.AutoCompleteFinishedLeaves()

	var employee models.Employee
	_ = s.DB.Where("id = ?", workLeave.EmployeeID).First(&employee)

	// approver sudah ada dari query sebelumnya

	_ = s.DB.Where("employee_id = ? AND year = ?", workLeave.EmployeeID, year).
		First(&leaveBalance)

	totalDay := int(workLeave.EndDate.Sub(workLeave.StartDate).Hours()/24) + 1

	fileURL := ""
	if workLeave.Files != "" {
		if url, err := utils.GeneratePresignedURL(context.Background(), workLeave.Files, 24*time.Hour); err == nil {
			fileURL = url
		}
	}

	payload := dto.WorkLeavePayload{
		ID:               workLeave.ID.String(),
		EmployeeID:       workLeave.EmployeeID.String(),
		CompanyProfileID: workLeave.CompanyProfileID.String(),
		EmployeeName:     employee.FullName,
		LeaveType:        workLeave.Type,
		StartDate:        helpers.DateFormat(workLeave.StartDate),
		EndDate:          helpers.DateFormat(workLeave.EndDate),
		Used:             leaveBalance.Used,
		MaxQuantity:      leaveBalance.MaxQuantity,
		TotalDay:         totalDay,
		Reason:           workLeave.Reason,
		Status:           workLeave.Status,
		ApprovedByName:   approver.FullName,
		IsAutoGenerated:  workLeave.IsAutoGenerated,
		Files:            fileURL,
	}

	return &payload, nil
}

func (s *WorkLeaveManagementService) DataWorkLeave(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataWorkLeave, error) {

	var workLeaves []models.WorkLeave

	if err := s.DB.
		Preload("LeaveBalance").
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
		if wl.LeaveBalance != nil {
			used = wl.LeaveBalance.Used
			maxQty = wl.LeaveBalance.MaxQuantity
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
		Preload("LeaveBalance").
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
	if wl.LeaveBalance != nil {
		used = wl.LeaveBalance.Used
		maxQty = wl.LeaveBalance.MaxQuantity
	}

	payload := dto.WorkLeavePayload{
		ID:               wl.ID.String(),
		EmployeeID:       wl.EmployeeID.String(),
		CompanyProfileID: wl.CompanyProfileID.String(),
		EmployeeName:     wl.Employee.FullName,
		LeaveType:        wl.Type,
		StartDate:        helpers.DateFormat(wl.StartDate),
		EndDate:          helpers.DateFormat(wl.EndDate),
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
