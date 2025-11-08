package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"humadify/config"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

type CompanyProfileServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error

	UpdateCompanyPicture(userID, employeeID, companyID uuid.UUID, req *dto.CompanyPictureUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	UpdateCompanyInformation(userID, employeeID, companyID uuid.UUID, req *dto.CompanyInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	UpdateOwnerInformation(userID, employeeID, companyID uuid.UUID, req *dto.OwnerInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error)
	UploadCompanyDocument(userID, employeeID, companyID uuid.UUID, req *dto.FileDocument, ipAddress string) (*dto.CompanyProfileResponse, error)
	DeleteCompanyDocument(userID, employeeID, companyID, fileID uuid.UUID, ipAddress string) (*dto.CompanyProfileResponse, error)

	DataFilesCompany(companyID uuid.UUID) ([]dto.FileDocumentData, error)
	DataCompanyProfile(companyID uuid.UUID) (*dto.CompanyProfileResponse, error)
}

type CompanyProfileService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewCompanyProfileService(db *gorm.DB, cfg *config.Config) CompanyProfileServiceInterface {
	return &CompanyProfileService{
		DB:  db,
		Cfg: cfg,
	}
}

func safeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// func generateMinioPublicURL(objectPath string) string {
// 	if objectPath == "" {
// 		return ""
// 	}
// 	return fmt.Sprintf("%s/%s/%s",
// 		config.Cfg.MinioPublicURL,
// 		config.Cfg.MinioBucket,
// 		objectPath,
// 	)
// }

func (s *CompanyProfileService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func (s *CompanyProfileService) UpdateCompanyPicture(userID, employeeID, companyID uuid.UUID, req *dto.CompanyPictureUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {

	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		ctx := context.Background()
		basePath := fmt.Sprintf("company/%s", company.ID.String())

		if req.CoverPicture != nil && req.CoverPicture.Size > 0 {
			uploadRes, err := utils.UploadFileToMinio(ctx, req.CoverPicture, basePath+"/cover_picture_"+req.CoverPicture.Filename)
			if err != nil {
				return fmt.Errorf("failed to upload cover picture: %w", err)
			}
			company.CoverPicture = uploadRes.ObjectName
		}

		if req.Picture != nil && req.Picture.Size > 0 {
			uploadRes, err := utils.UploadFileToMinio(ctx, req.Picture, basePath+"/picture_"+req.Picture.Filename)
			if err != nil {
				return fmt.Errorf("failed to upload picture: %w", err)
			}
			company.Picture = uploadRes.ObjectName
		}

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update company pictures: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, "update company picture", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var pkgHistory models.CompanyPackageHistory
		if err := tx.Where("company_profile_id = ? AND is_active = ?", company.ID, true).
			Order("created_at DESC").
			Preload("Package").
			First(&pkgHistory).Error; err != nil && err != gorm.ErrRecordNotFound {
			return fmt.Errorf("failed to get active company package history: %w", err)
		}

		var (
			publicCover   string
			publicPicture string
		)

		if company.CoverPicture != "" {
			coverURL, err := utils.GeneratePresignedURL(ctx, company.CoverPicture, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate cover picture URL: %w", err)
			}
			publicCover = coverURL
		}

		if company.Picture != "" {
			pictureURL, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate picture URL: %w", err)
			}
			publicPicture = pictureURL
		}

		// ===== Build Response =====
		resp = &dto.CompanyProfileResponse{
			ID:            company.ID.String(),
			IDCompany:     safeString(company.IDCompany),
			Name:          company.Name,
			EmployeeCount: company.EmployeeCount,
			PackageName: func() string {
				if pkgHistory.Package != nil {
					return pkgHistory.Package.Name
				}
				return ""
			}(),
			IsActive:      pkgHistory.IsActive,
			BussinessType: company.BussinessType,
			CoverPicture:  publicCover,
			Picture:       publicPicture,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) UpdateCompanyInformation(userID, employeeID, companyID uuid.UUID, req *dto.CompanyInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {

	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.Preload("Files").First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		capitalize := func(s string) string {
			if s == "" {
				return s
			}
			return strings.ToUpper(s[:1]) + s[1:]
		}

		if req.Name != nil {
			company.Name = capitalize(*req.Name)
		}
		if req.FoundedYear != nil {
			company.FoundedYear = req.FoundedYear
		}
		if req.BussinessType != nil {
			company.BussinessType = capitalize(*req.BussinessType)
		}
		if req.Email != nil {
			company.EmailAddress = req.Email
		}
		if req.Telephone != nil {
			company.PhoneNumberCompany = req.Telephone
		}
		if req.Website != nil {
			company.Website = req.Website
		}
		if req.NPWP != nil {
			company.NPWP = req.NPWP
		}
		if req.RegionCode != nil {
			company.RegionCode = req.RegionCode
		}
		if req.Address != nil {
			company.Address = req.Address
		}
		if req.Instagram != nil {
			company.Instagram = req.Instagram
		}
		if req.Facebook != nil {
			company.Facebook = req.Facebook
		}
		if req.Youtube != nil {
			company.Youtube = req.Youtube
		}

		company.UpdatedAt = time.Now()

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update company information: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, "updated company information", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.CompanyProfileResponse{
			ID:          company.ID.String(),
			Name:        company.Name,
			FoundedYear: safeString(req.FoundedYear),
			Email:       safeString(company.EmailAddress),
			Telephone:   safeString(company.PhoneNumberCompany),
			Website:     safeString(company.Website),
			NPWP:        safeString(company.NPWP),
			RegionCode:  safeString(company.RegionCode),
			Address:     safeString(company.Address),
			Instagram:   safeString(company.Instagram),
			Facebook:    safeString(company.Facebook),
			Youtube:     safeString(company.Youtube),
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) UpdateOwnerInformation(userID, employeeID, companyID uuid.UUID, req *dto.OwnerInformationUpdate, ipAddress string) (*dto.CompanyProfileResponse, error) {
	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		if req.OwnerName != nil {
			company.OwnerName = req.OwnerName
		}
		if req.OwnerPosition != nil {
			company.OwnerPosition = req.OwnerPosition
		}
		if req.OwnerEmail != nil {
			company.OwnerEmail = req.OwnerEmail
		}
		if req.OwnerPhoneNumber != nil {
			company.OwnerPhoneNumber = req.OwnerPhoneNumber
		}

		company.UpdatedAt = time.Now()

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update owner information: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, "updated owner information", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.CompanyProfileResponse{
			ID:               company.ID.String(),
			Name:             company.Name,
			OwnerName:        safeString(company.OwnerName),
			OwnerPosition:    safeString(company.OwnerPosition),
			OwnerEmail:       safeString(company.OwnerEmail),
			OwnerPhoneNumber: safeString(company.OwnerPhoneNumber),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DataFilesCompany(companyID uuid.UUID) ([]dto.FileDocumentData, error) {
	ctx := context.Background()
	var fileData []dto.FileDocumentData

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// Pastikan perusahaan ada
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get company files: %w", err)
		}

		fileData = make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return fileData, nil
}

func (s *CompanyProfileService) UploadCompanyDocument(userID, employeeID, companyID uuid.UUID, req *dto.FileDocument, ipAddress string) (*dto.CompanyProfileResponse, error) {

	ctx := context.Background()
	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		if req.File == nil {
			return fmt.Errorf("no file provided")
		}

		folder := fmt.Sprintf("company_documents/%s", companyID.String())
		uploadResult, err := utils.UploadFileToMinio(ctx, req.File, folder)
		if err != nil {
			return fmt.Errorf("failed to upload to MinIO: %w", err)
		}

		newFile := models.File{
			CompanyProfileID: company.ID,
			FileName:         req.FileName,
			FilePath:         uploadResult.ObjectName,
		}
		if err := tx.Create(&newFile).Error; err != nil {
			return fmt.Errorf("failed to save file metadata: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, fmt.Sprintf("uploaded document: %s", req.FileName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get company files: %w", err)
		}

		fileData := make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		resp = &dto.CompanyProfileResponse{
			ID:   company.ID.String(),
			Name: company.Name,
			File: fileData,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DeleteCompanyDocument(userID, employeeID, companyID, fileID uuid.UUID, ipAddress string) (*dto.CompanyProfileResponse, error) {

	ctx := context.Background()
	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.CompanyProfile
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		var file models.File
		if err := tx.First(&file, "id = ? AND company_profile_id = ?", fileID, company.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("file not found")
			}
			return fmt.Errorf("failed to find file: %w", err)
		}

		if err := database.MinioClient.RemoveObject(ctx, config.Cfg.MinioBucket, file.FilePath, minio.RemoveObjectOptions{}); err != nil {
			return fmt.Errorf("failed to delete file from MinIO: %w", err)
		}

		if err := tx.Delete(&file).Error; err != nil {
			return fmt.Errorf("failed to delete file metadata: %w", err)
		}

		if err := s.LogAction(tx, userID, company.ID, fmt.Sprintf("deleted document: %s", file.FileName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var files []models.File
		if err := tx.Where("company_profile_id = ?", company.ID).Find(&files).Error; err != nil {
			return fmt.Errorf("failed to get remaining files: %w", err)
		}

		fileData := make([]dto.FileDocumentData, len(files))
		for i, f := range files {
			presignedURL, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
			if err != nil {
				return fmt.Errorf("failed to generate presigned url for file %s: %w", f.FileName, err)
			}

			fileData[i] = dto.FileDocumentData{
				ID:       f.ID.String(),
				FileName: f.FileName,
				File:     presignedURL,
			}
		}

		resp = &dto.CompanyProfileResponse{
			ID:   company.ID.String(),
			Name: company.Name,
			File: fileData,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *CompanyProfileService) DataCompanyProfile(companyID uuid.UUID) (*dto.CompanyProfileResponse, error) {
	ctx := context.Background()

	var company models.CompanyProfile
	if err := s.DB.
		Preload("CurrentPackage").
		Preload("CompanyPackageHistory", "is_active = ?", true).
		First(&company, "id = ?", companyID).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("company not found")
		}
		return nil, fmt.Errorf("failed to get company profile: %w", err)
	}

	var files []models.File
	if err := s.DB.Where("company_profile_id = ?", companyID).Find(&files).Error; err != nil {
		return nil, fmt.Errorf("failed to get company files: %w", err)
	}

	fileData := make([]dto.FileDocumentData, len(files))
	for i, f := range files {
		url, err := utils.GeneratePresignedURL(ctx, f.FilePath, 24*time.Hour)
		if err != nil {
			return nil, fmt.Errorf("failed to generate file URL for %s: %w", f.FileName, err)
		}

		fileData[i] = dto.FileDocumentData{
			ID:       f.ID.String(),
			FileName: f.FileName,
			File:     url,
		}
	}

	// Hitung jumlah karyawan
	var employeeCount int64
	if err := s.DB.Model(&models.Employee{}).
		Where("company_profile_id = ?", companyID).
		Count(&employeeCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count employees: %w", err)
	}

	var activePackage *models.CompanyPackageHistory
	if len(company.CompanyPackageHistory) > 0 {
		activePackage = &company.CompanyPackageHistory[0]
	}

	getString := func(s *string) string {
		if s != nil {
			return *s
		}
		return ""
	}
	getDate := func(t *time.Time) string {
		if t != nil {
			return t.Format("02 January 2006")
		}
		return ""
	}

	var coverURL, pictureURL string
	if company.CoverPicture != "" {
		url, err := utils.GeneratePresignedURL(ctx, company.CoverPicture, 24*time.Hour)
		if err == nil {
			coverURL = url
		}
	}
	if company.Picture != "" {
		url, err := utils.GeneratePresignedURL(ctx, company.Picture, 24*time.Hour)
		if err == nil {
			pictureURL = url
		}
	}

	resp := &dto.CompanyProfileResponse{
		ID:            company.ID.String(),
		IDCompany:     getString(company.IDCompany),
		Name:          company.Name,
		EmployeeCount: int(employeeCount),
		CoverPicture:  coverURL,
		Picture:       pictureURL,
		PackageName: func() string {
			if company.CurrentPackage != nil {
				return company.CurrentPackage.Name
			} else {
				return ""
			}
		}(),
		IsActive:         activePackage != nil && activePackage.IsActive,
		BussinessType:    company.BussinessType,
		FoundedYear:      getString(company.FoundedYear),
		Email:            getString(company.EmailAddress),
		Telephone:        getString(company.PhoneNumberCompany),
		Website:          getString(company.Website),
		NPWP:             getString(company.NPWP),
		RegionCode:       getString(company.RegionCode),
		Address:          getString(company.Address),
		Instagram:        getString(company.Instagram),
		Facebook:         getString(company.Facebook),
		Youtube:          getString(company.Youtube),
		OwnerName:        getString(company.OwnerName),
		OwnerPosition:    getString(company.OwnerPosition),
		OwnerEmail:       getString(company.OwnerEmail),
		OwnerPhoneNumber: getString(company.OwnerPhoneNumber),
		File:             fileData,
		StartDate: func() string {
			if activePackage != nil {
				return activePackage.StartDate.Format("02 January 2006")
			}
			return ""
		}(),
		EndDate: func() string {
			if activePackage != nil {
				return getDate(activePackage.EndDate)
			}
			return ""
		}(),
	}

	return resp, nil
}
