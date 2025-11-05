package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hcmosi-backend/config"
	"hcmosi-backend/database"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

type LeaveRequestServiceInterface interface {
	LogAction(userID uuid.UUID, companyID uuid.UUID, action string) *dto.LeaveRequestError
	RefreshLeaveTickets() error
	CreateLeaveRequest(input dto.LeaveRequestCreateDTO) (*dto.LeaveRequestResponseDTO, error)
	ReviewLeaveRequest(leaveID uuid.UUID, input dto.LeaveRequestReviewDTO) (*dto.LeaveRequestResponseDTO, error)
	GetDataAllLeaveRequest(companyID string) ([]dto.LeaveRequestResponseDTO, error)
	GetDataLeaveByUser(employeeID string) ([]dto.LeaveRequestResponseDTO, error)
}

type LeaveRequestService struct {
	DB *gorm.DB
}

func NewWorkLeaveService(db *gorm.DB) LeaveRequestServiceInterface {
	return &LeaveRequestService{
		DB: db,
	}
}

func (s *LeaveRequestService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) *dto.LeaveRequestError {
	var user models.Users
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		return &dto.LeaveRequestError{
			Error:  "cannot_log_action",
			Detail: "User not found",
		}
	}

	logEntry := models.Logs{
		ID:        uuid.New(),
		UserID:    userID,
		CompanyID: companyID,
		Action:    action,
		Timestamp: time.Now().UTC(),
	}

	if err := s.DB.Create(&logEntry).Error; err != nil {
		return &dto.LeaveRequestError{
			Error:  "cannot_log_action",
			Detail: err.Error(),
		}
	}

	return nil
}

func (s *LeaveRequestService) RefreshLeaveTickets() error {
	var tickets []models.LeaveTicket
	if err := s.DB.Find(&tickets).Error; err != nil {
		return err
	}

	for _, t := range tickets {
		remaining := t.Quantity - t.Used
		if remaining < 5 {
			t.Quantity = 5
			t.UpdatedAt = time.Now()
			if err := s.DB.Save(&t).Error; err != nil {
				return fmt.Errorf("failed to refresh ticket for employee %s type %s: %w", t.EmployeeID, t.LeaveType, err)
			}
		}
	}

	return nil
}

func (s *LeaveRequestService) CreateLeaveRequest(input dto.LeaveRequestCreateDTO) (*dto.LeaveRequestResponseDTO, error) {
	employeeUUID, err := uuid.Parse(input.EmployeeID)
	if err != nil {
		return nil, fmt.Errorf("invalid employee_id: %w", err)
	}

	companyUUID, err := uuid.Parse(input.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("invalid company_id: %w", err)
	}

	if input.EndDate.Before(input.StartDate) {
		return nil, errors.New("invalid date range: endDate must be after startDate")
	}

	totalDays := int(input.EndDate.Sub(input.StartDate).Hours()/24) + 1

	var resp *dto.LeaveRequestResponseDTO

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Ambil tiket cuti
		var ticket models.LeaveTicket
		if err := tx.Where("employee_id = ?", employeeUUID).First(&ticket).Error; err != nil {
			return fmt.Errorf("no ticket: %w", err)
		}

		// 2. Parse LeaveType JSON
		var leaveTypes []string
		if err := json.Unmarshal(ticket.LeaveType, &leaveTypes); err != nil {
			return fmt.Errorf("invalid ticket: %w", err)
		}

		found := false
		for _, lt := range leaveTypes {
			if lt == input.LeaveType {
				found = true
				break
			}
		}
		if !found {
			return errors.New("invalid leave type: employee does not have this leave type")
		}

		// 3. Cek sisa tiket
		remaining := ticket.Quantity - ticket.Used
		if remaining < totalDays {
			return fmt.Errorf("insufficient ticket: remaining %d, required %d", remaining, totalDays)
		}

		// 4. Upload files ke MinIO
		var filesDTO []dto.LeaveRequestFileDTO
		for _, f := range input.Files {
			objectName := fmt.Sprintf("%s/%d_%s", employeeUUID.String(), time.Now().UnixNano(), f.Filename)

			uploadInfo, err := database.MinioClient.PutObject(
				context.Background(),
				config.Cfg.MinioBucket,
				objectName,
				strings.NewReader(f.URL), // ⚠️ cek lagi: ini konten atau URL?
				int64(len(f.URL)),
				minio.PutObjectOptions{ContentType: "application/octet-stream"},
			)
			if err != nil {
				return fmt.Errorf("failed to upload file %s: %w", f.Filename, err)
			}

			filesDTO = append(filesDTO, dto.LeaveRequestFileDTO{
				Filename: f.Filename,
				URL:      fmt.Sprintf("%s/%s", config.Cfg.MinioBucket, uploadInfo.Key),
				Size:     uploadInfo.Size,
			})
		}

		// 5. Simpan LeaveRequest
		filesJSON, _ := json.Marshal(filesDTO)
		leave := models.LeaveRequest{
			CompanyID:     companyUUID,
			EmployeeID:    employeeUUID,
			LeaveType:     input.LeaveType,
			StartDate:     input.StartDate,
			EndDate:       input.EndDate,
			TotalDays:     totalDays,
			Reason:        input.Reason,
			Status:        "pending",
			Files:         filesJSON,
			LeaveTicketID: &ticket.ID,
		}

		if err := tx.Create(&leave).Error; err != nil {
			return fmt.Errorf("failed to create leave request: %w", err)
		}

		// 6. Build response
		resp = &dto.LeaveRequestResponseDTO{
			CompanyID:     companyUUID.String(),
			EmployeeID:    employeeUUID.String(),
			LeaveType:     leave.LeaveType,
			StartDate:     leave.StartDate,
			EndDate:       leave.EndDate,
			TotalDays:     leave.TotalDays,
			Reason:        leave.Reason,
			Status:        leave.Status,
			Files:         filesDTO,
			LeaveTicketID: &ticket.ID,
			TicketUsed:    nil,
			CreatedAt:     leave.CreatedAt,
			UpdatedAt:     leave.UpdatedAt,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *LeaveRequestService) ReviewLeaveRequest(leaveID uuid.UUID, input dto.LeaveRequestReviewDTO) (*dto.LeaveRequestResponseDTO, error) {
	var resp *dto.LeaveRequestResponseDTO

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Cari leave request
		var leave models.LeaveRequest
		if err := tx.Preload("LeaveTicket").First(&leave, "id = ?", leaveID).Error; err != nil {
			return fmt.Errorf("failed to find leave request: %w", err)
		}

		// 2. Validasi status
		if leave.Status != "pending" {
			return errors.New("leave request is not in pending status")
		}

		// 3. Update sesuai status
		now := time.Now()
		switch input.Status {
		case "approved":
			if leave.LeaveTicket != nil {
				remaining := leave.LeaveTicket.Quantity - leave.LeaveTicket.Used
				if remaining < leave.TotalDays {
					return fmt.Errorf("insufficient ticket: remaining %d, required %d", remaining, leave.TotalDays)
				}

				leave.LeaveTicket.Used += leave.TotalDays
				if err := tx.Save(leave.LeaveTicket).Error; err != nil {
					return fmt.Errorf("failed to update leave ticket: %w", err)
				}
			}
			reviewerUUID, err := uuid.Parse(input.ReviewedBy)
			if err != nil {
				tx.Rollback()
				return nil
			}

			leave.Status = "approved"
			leave.ReviewedBy = &reviewerUUID
			leave.ReviewedAt = &now

		case "rejected":
			if input.RejectReason == nil {
				return errors.New("reject reason is required")
			}

			reviewerUUID, err := uuid.Parse(input.ReviewedBy)
			if err != nil {
				tx.Rollback()
				return nil
			}

			leave.Status = "rejected"
			leave.RejectReason = input.RejectReason
			leave.ReviewedBy = &reviewerUUID
			leave.ReviewedAt = &now
		default:
			return fmt.Errorf("invalid status: %s", input.Status)
		}

		// 4. Simpan update leave
		if err := tx.Save(&leave).Error; err != nil {
			return fmt.Errorf("failed to update leave request: %w", err)
		}

		// 5. Parse file JSON -> DTO
		var filesDTO []dto.LeaveRequestFileDTO
		if leave.Files != nil {
			_ = json.Unmarshal(leave.Files, &filesDTO)
		}

		var reviewer *string
		if leave.ReviewedBy != nil {
			val := leave.ReviewedBy.String()
			reviewer = &val
		}

		// 6. Build response
		resp = &dto.LeaveRequestResponseDTO{
			CompanyID:     leave.CompanyID.String(),
			EmployeeID:    leave.EmployeeID.String(),
			LeaveType:     leave.LeaveType,
			StartDate:     leave.StartDate,
			EndDate:       leave.EndDate,
			TotalDays:     leave.TotalDays,
			Reason:        leave.Reason,
			Status:        leave.Status,
			ReviewedBy:    reviewer,
			ReviewedAt:    leave.ReviewedAt,
			RejectReason:  leave.RejectReason,
			Files:         filesDTO,
			LeaveTicketID: leave.LeaveTicketID,
			TicketUsed:    &leave.LeaveTicket.Used,
			CreatedAt:     leave.CreatedAt,
			UpdatedAt:     leave.UpdatedAt,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *LeaveRequestService) GetDataLeaveByUser(employeeID string) ([]dto.LeaveRequestResponseDTO, error) {
	var leaveRequests []models.LeaveRequest

	if err := s.DB.
		Where("employee_id = ?", employeeID).
		Order("created_at DESC").
		Find(&leaveRequests).Error; err != nil {
		return nil, err
	}

	// mapping ke DTO
	result := make([]dto.LeaveRequestResponseDTO, len(leaveRequests))
	for i, leave := range leaveRequests {
		var reviewer *string
		if leave.ReviewedBy != nil {
			val := leave.ReviewedBy.String()
			reviewer = &val
		}

		result[i] = dto.LeaveRequestResponseDTO{
			ID:           leave.ID.String(),
			EmployeeID:   leave.EmployeeID.String(),
			LeaveType:    leave.LeaveType,
			StartDate:    leave.StartDate,
			EndDate:      leave.EndDate,
			TotalDays:    leave.TotalDays,
			Status:       leave.Status,
			RejectReason: leave.RejectReason,
			ReviewedBy:   reviewer,
			ReviewedAt:   leave.ReviewedAt,
			CreatedAt:    leave.CreatedAt,
		}
	}

	return result, nil
}

func (s *LeaveRequestService) GetDataAllLeaveRequest(companyID string) ([]dto.LeaveRequestResponseDTO, error) {
	var leaveRequests []models.LeaveRequest

	// asumsi ada field CompanyID di model.LeaveRequest
	cid, err := uuid.Parse(companyID)
	if err != nil {
		return nil, err
	}

	if err := s.DB.
		Where("company_id = ?", cid).
		Order("created_at DESC").
		Find(&leaveRequests).Error; err != nil {
		return nil, err
	}

	// mapping ke DTO
	result := make([]dto.LeaveRequestResponseDTO, len(leaveRequests))
	for i, leave := range leaveRequests {
		var reviewer *string
		if leave.ReviewedBy != nil {
			val := leave.ReviewedBy.String()
			reviewer = &val
		}

		result[i] = dto.LeaveRequestResponseDTO{
			ID:           leave.ID.String(),
			EmployeeID:   leave.EmployeeID.String(),
			LeaveType:    leave.LeaveType,
			StartDate:    leave.StartDate,
			EndDate:      leave.EndDate,
			TotalDays:    leave.TotalDays,
			Status:       leave.Status,
			RejectReason: leave.RejectReason,
			ReviewedBy:   reviewer,
			ReviewedAt:   leave.ReviewedAt,
			CreatedAt:    leave.CreatedAt,
		}
	}

	return result, nil
}
