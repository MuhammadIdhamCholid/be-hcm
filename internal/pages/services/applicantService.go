package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ApplicantServiceInterface interface {
	LogApplicantAction(tx *gorm.DB, applicantID uuid.UUID, action, ipAddress string) error
	CreateApplicant(req *dto.ApplicantRequest, jobVacancyID, companyID uuid.UUID, ipAddress string) (*dto.ApplicantPayload, error)

	DataJobVacancy(ctx context.Context, limit int) (*dto.DataJobVacancy, error)
	DetailJobVacancy(ctx context.Context, jobVacancyID uuid.UUID) (*dto.JobVacancyInfo, error)
}

type ApplicantService struct {
	DB *gorm.DB
}

func NewApplicantService(db *gorm.DB) ApplicantServiceInterface {
	return &ApplicantService{
		DB: db,
	}
}

func (s *ApplicantService) LogApplicantAction(tx *gorm.DB, applicantID uuid.UUID, action, ipAddress string) error {
	var applicant models.Applicant
	if err := tx.Preload("JobVacancy").Preload("CompanyProfile").First(&applicant, "id = ?", applicantID).Error; err != nil {
		return fmt.Errorf("applicant not found: %w", err)
	}

	jobName := "unknown job"
	if applicant.JobVacancy != nil {
		jobName = applicant.JobVacancy.Position
	}

	companyName := "unknown company"
	if applicant.CompanyProfile != nil {
		companyName = applicant.CompanyProfile.Name
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           nil,
		CompanyProfileID: &applicant.CompanyProfileID,
		Action:           fmt.Sprintf("%s by applicant %s for job %s at company %s", action, applicant.FullName, jobName, companyName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create applicant log entry: %w", err)
	}

	return nil
}

func (s *ApplicantService) DataJobVacancy(ctx context.Context, limit int) (*dto.DataJobVacancy, error) {
	now := time.Now()

	var jobs []models.JobVacancy

	// FETCH DATA dgn aturan:
	// 1. published_date <= now
	// 2. closed_date IS NULL atau closed_date > now
	if err := s.DB.
		Preload("CompanyProfile").
		Where("published_date <= ?", now).
		Where("closed_date IS NULL OR closed_date > ?", now).
		Order("published_date DESC").
		Limit(limit).
		Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch job vacancies for landing page: %w", err)
	}

	// COUNT dgn filter yg sama
	var count int64
	if err := s.DB.Model(&models.JobVacancy{}).
		Where("published_date <= ?", now).
		Where("closed_date IS NULL OR closed_date > ?", now).
		Count(&count).Error; err != nil {
		return nil, fmt.Errorf("failed to count job vacancies: %w", err)
	}

	// Build Payload
	payloads := make([]dto.JobVacancyInfo, 0, len(jobs))

	for _, job := range jobs {

		var pictureURL string
		if job.CompanyProfile != nil && job.CompanyProfile.Picture != "" {
			if url, err := utils.GeneratePresignedURL(ctx, job.CompanyProfile.Picture, 24*time.Hour); err == nil {
				pictureURL = url
			}
		}

		// Decode qualifications
		var qualList []string
		if len(job.Qualifications) > 0 {
			_ = json.Unmarshal(job.Qualifications, &qualList)
		}
		qualList = helpers.NormalizeStringSlice(qualList)

		payloads = append(payloads, dto.JobVacancyInfo{
			ID:               job.ID.String(),
			CompanyProfileID: job.CompanyProfileID.String(),
			Picture:          pictureURL,
			CompanyName:      job.CompanyProfile.Name,
			Location:         job.Location,
			Position:         job.Position,
			JobType:          job.JobType,
			Description:      job.Description,
			Qualification:    qualList,
			PublishedDate:    helpers.DateFormat(job.PublishedDate),
			ClosedDate:       helpers.DateFormat(job.ClosedDate),
		})
	}

	return &dto.DataJobVacancy{
		Count: int(count),
		Data:  payloads,
	}, nil
}


func (s *ApplicantService) DetailJobVacancy(ctx context.Context, jobVacancyID uuid.UUID) (*dto.JobVacancyInfo, error) {
	var job models.JobVacancy

	if err := s.DB.
		Preload("CompanyProfile").
		Where("id = ?", jobVacancyID).
		First(&job).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("job vacancy not found")
		}

		return nil, fmt.Errorf("failed to fetch job vacancy detail: %w", err)
	}

	// --- Picture dari CompanyProfile ---
	var pictureURL string
	if job.CompanyProfile != nil && job.CompanyProfile.Picture != "" {
		if url, err := utils.GeneratePresignedURL(ctx, job.CompanyProfile.Picture, 24*time.Hour); err == nil {
			pictureURL = url
		}
	}

	// --- Decode qualifications JSON ---
	var qualList []string
	if len(job.Qualifications) > 0 {
		_ = json.Unmarshal(job.Qualifications, &qualList)
	}
	qualList = helpers.NormalizeStringSlice(qualList)

	resp := &dto.JobVacancyInfo{
		ID:               job.ID.String(),
		CompanyProfileID: job.CompanyProfileID.String(),
		Picture:          pictureURL,
		CompanyName:      job.CompanyProfile.Name,
		Location:         job.Location,
		Position:         job.Position,
		JobType:          job.JobType,
		Description:      job.Description,
		Qualification:    qualList,
		PublishedDate:    helpers.DateFormat(job.PublishedDate),
		ClosedDate:       helpers.DateFormat(job.ClosedDate),
	}

	return resp, nil
}


func (s *ApplicantService) CreateApplicant(req *dto.ApplicantRequest, jobVacancyID, companyID uuid.UUID, ipAddress string) (*dto.ApplicantPayload, error) {
	ctx := context.Background()
	var resp *dto.ApplicantPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		birthDate, err := time.Parse("02/01/2006", req.BirthDate)
		if err != nil {
			return fmt.Errorf("invalid birthDate format (expected DD/MM/YYYY): %w", err)
		}

		cvPath := ""
		cvURL := ""
		if req.CVFile != nil {
			folder := fmt.Sprintf("applicants/%s/cv", companyID.String())
			uploadResult, err := utils.UploadFileToMinio(ctx, req.CVFile, folder)
			if err != nil {
				return fmt.Errorf("failed to upload CV to MinIO: %w", err)
			}
			cvPath = uploadResult.ObjectName
			if presignedURL, err := utils.GeneratePresignedURL(ctx, cvPath, 24*time.Hour); err == nil {
				cvURL = presignedURL
			}
		}

		certPath := ""
		certURL := ""
		if req.CertificateFile != nil {
			folder := fmt.Sprintf("applicants/%s/certificate", companyID.String())
			uploadResult, err := utils.UploadFileToMinio(ctx, req.CertificateFile, folder)
			if err != nil {
				return fmt.Errorf("failed to upload certificate to MinIO: %w", err)
			}
			certPath = uploadResult.ObjectName
			if presignedURL, err := utils.GeneratePresignedURL(ctx, certPath, 24*time.Hour); err == nil {
				certURL = presignedURL
			}
		}

		applicant := models.Applicant{
			ID:               uuid.New(),
			CompanyProfileID: companyID,
			JobVacancyID:     jobVacancyID,
			FullName:         req.FullName,
			PhoneNumber:      req.PhoneNumber,
			Email:            req.Email,
			Address:          req.Address,
			BirthPlace:       req.BirthPlace,
			BirthDate:        birthDate,
			Gender:           req.Gender,
			CVFile:           cvPath,
			CertificateFile:  certPath,
			Resume:           req.Resume,
			Status:           "Pending",
			AppliedAt:        time.Now(),
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if err := tx.Create(&applicant).Error; err != nil {
			return fmt.Errorf("failed to create applicant: %w", err)
		}

		if err := s.LogApplicantAction(tx, applicant.ID, "applied for job", ipAddress); err != nil {
			return fmt.Errorf("failed to log applicant action: %w", err)
		}

		resp = &dto.ApplicantPayload{
			ID:               applicant.ID.String(),
			FullName:         applicant.FullName,
			PhoneNumber:      applicant.PhoneNumber,
			Email:            applicant.Email,
			Address:          applicant.Address,
			BirthPlace:       applicant.BirthPlace,
			BirthDate:        applicant.BirthDate.Format("02 January 2006"),
			Gender:           applicant.Gender,
			CVFileURL:        cvURL,
			CertificateURL:   certURL,
			Resume:           applicant.Resume,
			Status:           applicant.Status,
			AppliedAt:        applicant.AppliedAt.Format("02 January 2006 15:04"),
			JobVacancyID:     jobVacancyID.String(),
			CompanyProfileID: companyID.String(),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}
