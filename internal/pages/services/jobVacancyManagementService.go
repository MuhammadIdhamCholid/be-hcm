package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobVacancyManagementServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error

	CreateJobVacancy(userID, employeeID, companyID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyPayload, error)
	UpdateJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyPayload, error)
	DeleteJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, ipAddress string) error

	DataJobVacancy(ctx context.Context, companyID uuid.UUID) (*dto.DataJobVacancy, error)
	DetailJobVacancy(ctx context.Context, companyID, jobVacancyID uuid.UUID) (*dto.JobVacancyPayload, error)
}

type JobVacancyManagementService struct {
	DB *gorm.DB
}

func NewJobVacancyManagementService(db *gorm.DB) JobVacancyManagementServiceInterface {
	return &JobVacancyManagementService{
		DB: db,
	}
}

func (s *JobVacancyManagementService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func (s *JobVacancyManagementService) CreateJobVacancy(userID, employeeID, companyID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyPayload, error) {
	ctx := context.Background()
	var resp *dto.JobVacancyPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var picturePath string
		var pictureURL string

		if req.Picture != nil {
			folder := fmt.Sprintf("job_vacancies/%s", companyID.String())

			uploadResult, err := utils.UploadFileToMinio(ctx, req.Picture, folder)
			if err != nil {
				return fmt.Errorf("failed to upload picture to MinIO: %w", err)
			}

			picturePath = uploadResult.ObjectName

			presignedURL, err := utils.GeneratePresignedURL(ctx, picturePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url: %w", err)
			}

			pictureURL = presignedURL
		}

		closedDate, err := time.Parse("02/01/2006", req.ClosedDate)
		if err != nil {
			return fmt.Errorf("invalid closedDate format (expected DD/MM/YYYY): %w", err)
		}

		qualificationText := strings.Join(req.Qualification, "\n")

		job := models.JobVacancy{
			CompanyProfileID: company.ID,
			CreatedByID:      employeeID,
			Picture:          picturePath,
			CompanyName:      req.CompanyName,
			Location:         req.Location,
			Position:         req.Position,
			JobType:          req.JobType,
			Description:      req.Description,
			Qualification:    qualificationText,
			PublishedDate:    time.Now(),
			ClosedDate:       &closedDate,
		}

		if err := tx.Create(&job).Error; err != nil {
			return fmt.Errorf("failed to create job vacancy: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, fmt.Sprintf("created job vacancy: %s", job.Position), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.JobVacancyPayload{
			ID:            job.ID.String(),
			CompanyName:   job.CompanyName,
			Location:      job.Location,
			Position:      job.Position,
			JobType:       job.JobType,
			Description:   job.Description,
			Qualification: strings.Split(job.Qualification, "\n"),
			PublishedDate: job.PublishedDate.Format("02 January 2006"),
			ClosedDate:    job.ClosedDate.Format("02 January 2006"),
		}

		if pictureURL != "" {
			resp.Picture = pictureURL
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *JobVacancyManagementService) UpdateJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, req *dto.JobVacancyRequest, ipAddress string) (*dto.JobVacancyPayload, error) {
	ctx := context.Background()
	var resp *dto.JobVacancyPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var job models.JobVacancy
		if err := tx.First(&job, "id = ? AND company_profile_id = ?", jobID, companyID).Error; err != nil {
			return fmt.Errorf("job vacancy not found: %w", err)
		}

		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		if req.Picture != nil {
			folder := fmt.Sprintf("job_vacancies/%s", companyID.String())

			uploadResult, err := utils.UploadFileToMinio(ctx, req.Picture, folder)
			if err != nil {
				return fmt.Errorf("failed to upload picture to MinIO: %w", err)
			}

			job.Picture = uploadResult.ObjectName
		}

		if req.CompanyName != "" {
			job.CompanyName = req.CompanyName
		}
		if req.Location != "" {
			job.Location = req.Location
		}
		if req.Position != "" {
			job.Position = req.Position
		}
		if req.JobType != "" {
			job.JobType = req.JobType
		}
		if req.Description != "" {
			job.Description = req.Description
		}
		if len(req.Qualification) > 0 {
			job.Qualification = strings.Join(req.Qualification, "\n")
		}
		if req.ClosedDate != "" {
			closedDate, err := time.Parse("02/01/2006", req.ClosedDate)
			if err != nil {
				return fmt.Errorf("invalid closedDate format (expected DD/MM/YYYY): %w", err)
			}
			job.ClosedDate = &closedDate
		}

		job.UpdatedAt = time.Now()
		job.UpdatedByID = &employeeID

		if err := tx.Save(&job).Error; err != nil {
			return fmt.Errorf("failed to update job vacancy: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, fmt.Sprintf("updated job vacancy: %s", job.Position), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var pictureURL string
		if job.Picture != "" {
			presignedURL, err := utils.GeneratePresignedURL(ctx, job.Picture, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned URL: %w", err)
			}
			pictureURL = presignedURL
		}

		resp = &dto.JobVacancyPayload{
			ID:            job.ID.String(),
			CompanyName:   job.CompanyName,
			Location:      job.Location,
			Position:      job.Position,
			JobType:       job.JobType,
			Description:   job.Description,
			Qualification: strings.Split(job.Qualification, "\n"),
			PublishedDate: job.PublishedDate.Format("02 January 2006"),
			ClosedDate:    job.ClosedDate.Format("02 January 2006"),
			Picture:       pictureURL,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *JobVacancyManagementService) DeleteJobVacancy(userID, employeeID, companyID, jobID uuid.UUID, ipAddress string) error {
	ctx := context.Background()

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var job models.JobVacancy
		if err := tx.First(&job, "id = ? AND company_profile_id = ?", jobID, companyID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("job vacancy not found")
			}
			return fmt.Errorf("failed to fetch job vacancy: %w", err)
		}

		if job.Picture != "" {
			if err := utils.DeleteFileFromMinio(ctx, job.Picture); err != nil {
				log.Printf("[WARN] failed to delete picture from MinIO: %v", err)
			}
		}

		if err := tx.Delete(&job).Error; err != nil {
			return fmt.Errorf("failed to delete job vacancy: %w", err)
		}

		if err := s.LogAction(tx, userID, companyID, fmt.Sprintf("deleted job vacancy: %s", job.Position), ipAddress); err != nil {
			return fmt.Errorf("failed to log delete action: %w", err)
		}

		log.Printf("[INFO] Job vacancy deleted successfully: %s", job.Position)
		return nil
	})
}

func (s *JobVacancyManagementService) DataJobVacancy(ctx context.Context, companyID uuid.UUID) (*dto.DataJobVacancy, error) {
	var jobs []models.JobVacancy
	var payloads []dto.JobVacancyPayload

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyID).
		Order("created_at DESC").
		Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch job vacancies: %w", err)
	}

	for _, job := range jobs {
		var pictureURL string
		if job.Picture != "" {
			if url, err := utils.GeneratePresignedURL(ctx, job.Picture, 24*time.Hour); err == nil {
				pictureURL = url
			}
		}

		payload := dto.JobVacancyPayload{
			ID:            job.ID.String(),
			Picture:       pictureURL,
			CompanyName:   job.CompanyName,
			Location:      job.Location,
			Position:      job.Position,
			JobType:       job.JobType,
			Description:   job.Description,
			Qualification: strings.Split(strings.TrimSpace(job.Qualification), "\n"),
			PublishedDate: job.PublishedDate.Format("02 January 2006"),
		}

		if job.ClosedDate != nil {
			payload.ClosedDate = job.ClosedDate.Format("02 January 2006")
		}

		payloads = append(payloads, payload)
	}

	resp := &dto.DataJobVacancy{
		Count: len(payloads),
		Data:  payloads,
	}

	return resp, nil
}


func (s *JobVacancyManagementService) DetailJobVacancy(ctx context.Context, companyID, jobVacancyID uuid.UUID) (*dto.JobVacancyPayload, error) {
	var job models.JobVacancy

	if err := s.DB.WithContext(ctx).
		Where("id = ? AND company_profile_id = ?", jobVacancyID, companyID).
		First(&job).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("job vacancy not found")
		}
		return nil, fmt.Errorf("failed to fetch job vacancy: %w", err)
	}

	var pictureURL string
	if job.Picture != "" {
		if url, err := utils.GeneratePresignedURL(ctx, job.Picture, 24*time.Hour); err == nil {
			pictureURL = url
		}
	}

	payload := &dto.JobVacancyPayload{
		ID:            job.ID.String(),
		CompanyName:   job.CompanyName,
		Location:      job.Location,
		Position:      job.Position,
		JobType:       job.JobType,
		Description:   job.Description,
		Qualification: strings.Split(strings.TrimSpace(job.Qualification), "\n"),
		PublishedDate: job.PublishedDate.Format("02 January 2006"),
	}

	if job.ClosedDate != nil {
		payload.ClosedDate = job.ClosedDate.Format("02 January 2006")
	}
	if pictureURL != "" {
		payload.Picture = pictureURL
	}

	return payload, nil
}
