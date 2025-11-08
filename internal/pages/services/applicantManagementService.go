package services

import (
	"context"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ApplicantManagementServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	UpdateApplicantStatus(applicantID, companyProfileID, userID, employeeID uuid.UUID, req *dto.ApprovalApplicantRequest, ipAddress string) (*dto.ApplicantPayload, error)

	DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error)
	DetailApplicant(ctx context.Context, companyProfileID, applicantID uuid.UUID) (*dto.ApplicantPayload, error)
}

type ApplicantManagementService struct {
	DB *gorm.DB
}

func NewApplicantManagementService(db *gorm.DB) ApplicantManagementServiceInterface {
	return &ApplicantManagementService{
		DB: db,
	}
}

func (s *ApplicantManagementService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func (s *ApplicantManagementService) UpdateApplicantStatus(applicantID, companyProfileID, userID, employeeID uuid.UUID, req *dto.ApprovalApplicantRequest, ipAddress string) (*dto.ApplicantPayload, error) {

	ctx := context.Background()
	var result *dto.ApplicantPayload

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var applicant models.Applicant
		if err := tx.Preload("CompanyProfile").Preload("JobVacancy").
			First(&applicant, "id = ?", applicantID).Error; err != nil {
			return fmt.Errorf("applicant not found: %w", err)
		}

		oldStatus := applicant.Status
		applicant.Status = req.Status

		if err := tx.Save(&applicant).Error; err != nil {
			return fmt.Errorf("failed to update status: %w", err)
		}

		var subject, message string
		companyName := "Perusahaan"
		if applicant.CompanyProfile != nil && applicant.CompanyProfile.Name != "" {
			companyName = applicant.CompanyProfile.Name
		}

		switch req.Status {
		case "rejected":
			subject = "Lamaran Anda Ditolak"
			message = fmt.Sprintf(
				"Halo %s,\n\nTerima kasih telah melamar di %s. Kami menghargai waktu dan usaha Anda.\nNamun, setelah pertimbangan, kami belum dapat melanjutkan lamaran Anda.\n\nSalam,\nTim HRD %s",
				applicant.FullName, companyName, companyName,
			)

		case "hired":
			subject = "Selamat! Anda Diterima"
			message = fmt.Sprintf(
				"Halo %s,\n\nSelamat! Anda telah diterima untuk posisi %s di %s.\nTim kami akan segera menghubungi Anda untuk proses onboarding.\n\nSalam,\nTim HRD %s",
				applicant.FullName,
				applicant.JobVacancy.Position,
				companyName,
				companyName,
			)

			passwordDefault := "passwordhcmosi"

			newUser := models.User{
				ID:               uuid.New(),
				CompanyProfileID: &companyProfileID,
				Email:            applicant.Email,
				Password:         passwordDefault,
				PasswordDefault:  passwordDefault,
				IsVerified:       false,
				NeedsProfile:     false,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}

			if err := tx.Create(&newUser).Error; err != nil {
				return fmt.Errorf("failed to create new user: %w", err)
			}

			now := time.Now()
			newEmployee := models.Employee{
				ID:               uuid.New(),
				UserID:           newUser.ID,
				CompanyProfileID: applicant.CompanyProfileID,
				FullName:         applicant.FullName,
				PhoneNumber:      &applicant.PhoneNumber,
				Address:          &applicant.Address,
				Status:           "active",
				JoinedDate:       &now,
				CreatedAt:        now,
				UpdatedAt:        now,
			}

			if err := tx.Create(&newEmployee).Error; err != nil {
				return fmt.Errorf("failed to create employee record: %w", err)
			}

			message += fmt.Sprintf("\n\nAkun Anda telah dibuat:\nEmail: %s\nPassword: %s\n\nSilakan login dan ubah password Anda setelah berhasil masuk.",
				newUser.Email, passwordDefault)

		default:
			subject = "Status Lamaran Diperbarui"
			message = fmt.Sprintf(
				"Halo %s,\n\nStatus lamaran Anda saat ini: %s.\n\nSalam,\nTim HRD %s",
				applicant.FullName, req.Status, companyName,
			)
		}

		if err := utils.SendEmail(applicant.Email, subject, message); err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}

		if err := s.LogAction(
			tx,
			userID,
			companyProfileID,
			fmt.Sprintf("Update applicant status from %s to %s", oldStatus, req.Status),
			ipAddress,
		); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp := mapApplicantToResponse(applicant)
		result = &resp
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *ApplicantManagementService) DataApplicant(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataApplicant, error) {
	var applicants []models.Applicant
	var payloads []dto.ApplicantPayload

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("applied_at DESC").
		Find(&applicants).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch applicants: %w", err)
	}

	for _, a := range applicants {
		payloads = append(payloads, mapApplicantToResponse(a))
	}

	resp := &dto.DataApplicant{
		Count: len(payloads),
		Data:  payloads,
	}

	return resp, nil
}


func (s *ApplicantManagementService) DetailApplicant(ctx context.Context, companyProfileID, applicantID uuid.UUID) (*dto.ApplicantPayload, error) {
	var applicant models.Applicant

	err := s.DB.WithContext(ctx).
		Where("id = ? AND company_profile_id = ?", applicantID, companyProfileID).
		First(&applicant).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("applicant not found")
		}
		return nil, fmt.Errorf("failed to fetch applicant: %w", err)
	}

	resp := mapApplicantToResponse(applicant)
	return &resp, nil
}

func mapApplicantToResponse(a models.Applicant) dto.ApplicantPayload {
	var birthDateStr string
	var appliedAtStr string

	if !a.BirthDate.IsZero() {
		birthDateStr = a.BirthDate.Format("2006-01-02")
	}
	if !a.AppliedAt.IsZero() {
		appliedAtStr = a.AppliedAt.Format("2006-01-02 15:04:05")
	}

	return dto.ApplicantPayload{
		ID:               a.ID.String(),
		FullName:         a.FullName,
		PhoneNumber:      a.PhoneNumber,
		Email:            a.Email,
		Address:          a.Address,
		BirthPlace:       a.BirthPlace,
		BirthDate:        birthDateStr,
		Gender:           a.Gender,
		CVFileURL:        a.CVFile,
		CertificateURL:   a.CertificateFile,
		Resume:           a.Resume,
		Status:           a.Status,
		AppliedAt:        appliedAtStr,
		JobVacancyID:     a.JobVacancyID.String(),
		CompanyProfileID: a.CompanyProfileID.String(),
	}
}
