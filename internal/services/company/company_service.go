package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hcmosi-backend/config"
	"hcmosi-backend/database"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type CompanyServiceInterface interface {
	LogAction(userID, companyID uuid.UUID, action string) error
	UpdateCompanyLocation(ctx context.Context, userID, companyID uuid.UUID, req dto.UpdateCompanyLocationRequest) (*dto.UpdateCompanyLocationResponse, error)
	GetCompanyProfile(companyID uuid.UUID) (*dto.CompanyProfileResponse, error)
	UpdateCompany(userID, companyID uuid.UUID, req dto.UpdateCompanyProfileRequest) (*dto.CompanyProfileResponse, error)
}

type CompanyService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewCompanyService(db *gorm.DB, cfg *config.Config) *CompanyService {
	return &CompanyService{
		DB:  db,
		Cfg: cfg,
	}
}

func (s *CompanyService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	var user models.Users
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("cannot log action: user not found")
	}

	logEntry := models.Logs{
		ID:        uuid.New(),
		UserID:    userID,
		CompanyID: companyID,
		Action:    action,
		Timestamp: time.Now().UTC(),
	}

	return s.DB.Create(&logEntry).Error
}

type nominatimResp struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

func (s *CompanyService) UpdateCompanyLocation(ctx context.Context, userID, companyID uuid.UUID, req dto.UpdateCompanyLocationRequest) (*dto.UpdateCompanyLocationResponse, error) {
	var resp *dto.UpdateCompanyLocationResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.Company
		if err := tx.First(&company, "id = ?", companyID).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// cek apakah user bagian dari company
		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("unauthorized: user is not part of this company")
		}

		lat := req.OfficeLatitude
		lon := req.OfficeLongitude

		// jika koordinat kosong, cari via OSM Nominatim
		if (lat == nil || lon == nil) && req.Address != "" {
			endpoint := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1",
				url.QueryEscape(req.Address))

			client := &http.Client{Timeout: 10 * time.Second}
			httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
			if err != nil {
				return fmt.Errorf("failed to create nominatim request: %w", err)
			}
			httpReq.Header.Set("User-Agent", "hcmosi-backend/1.0 (admin@yourapp.com)")

			r, err := client.Do(httpReq)
			if err != nil {
				return fmt.Errorf("failed to request nominatim: %w", err)
			}
			defer r.Body.Close()

			var results []nominatimResp
			if err := json.NewDecoder(r.Body).Decode(&results); err != nil {
				return fmt.Errorf("failed to decode nominatim response: %w", err)
			}

			if len(results) == 0 {
				return fmt.Errorf("cannot resolve address: %s", req.Address)
			}

			// parse ke float64
			var parsedLat, parsedLon float64
			if _, err := fmt.Sscanf(results[0].Lat, "%f", &parsedLat); err != nil {
				return fmt.Errorf("invalid lat from nominatim: %w", err)
			}
			if _, err := fmt.Sscanf(results[0].Lon, "%f", &parsedLon); err != nil {
				return fmt.Errorf("invalid lon from nominatim: %w", err)
			}

			lat = &parsedLat
			lon = &parsedLon
		}

		if lat == nil || lon == nil {
			return fmt.Errorf("latitude and longitude required if address cannot be resolved")
		}

		// update lokasi perusahaan
		company.Address = req.Address
		company.OfficeLatitude = lat
		company.OfficeLongitude = lon
		company.RadiusMeters = req.RadiusMeters

		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update company location: %w", err)
		}

		// logging
		logMsg := fmt.Sprintf("update company location by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.UpdateCompanyLocationResponse{
			CompanyID:       company.ID,
			Address:         company.Address,
			OfficeLatitude:  *company.OfficeLatitude,
			OfficeLongitude: *company.OfficeLongitude,
			RadiusMeters:    company.RadiusMeters,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}


func (s *CompanyService) GetCompanyProfile(companyID uuid.UUID) (*dto.CompanyProfileResponse, error) {
	var company models.Company
	if err := s.DB.First(&company, "id = ?", companyID).Error; err != nil {
		return nil, fmt.Errorf("company not found")
	}

	// ambil social media
	var social []string
	_ = json.Unmarshal(company.SocialMedia, &social)

	// ambil shifts
	var shifts []models.CompanyShift
	if err := s.DB.Where("company_id = ?", company.ID).Find(&shifts).Error; err != nil {
		return nil, fmt.Errorf("failed to load shifts: %w", err)
	}

	var shiftResponses []dto.CompanyShiftResponse
	for _, sh := range shifts {
		shiftResponses = append(shiftResponses, dto.CompanyShiftResponse{
			ID:        sh.ID,
			Name:      sh.Name,
			StartTime: sh.StartTime,
			EndTime:   sh.EndTime,
			CreatedAt: sh.CreatedAt,
			UpdatedAt: sh.UpdatedAt,
		})
	}

	resp := &dto.CompanyProfileResponse{
		ID:                company.ID,
		Name:              company.Name,
		Address:           company.Address,
		PhoneNumber:       company.PhoneNumber,
		EmailAddress:      company.EmailAddress,
		Website:           company.Website,
		NPWP:              company.NPWP,
		BusinessPermit:    company.BusinessPermit,
		Industry:          company.Industry,
		BusinessCategory:  company.BusinessCategory,
		FoundedYear:       company.FoundedYear,
		BusinessType:      company.BusinessType,
		EmployeeCount:     company.EmployeeCount,
		AnnualRevenue:     company.AnnualRevenue,
		PrimaryContact:    company.PrimaryContact,
		SocialMedia:       social,
		CustomerStatus:    company.CustomerStatus,
		CommunicationPref: company.CommunicationPref,
		Keywords:          company.Keywords,
		RegionCode:        company.RegionCode,
		DataSource:        company.DataSource,
		DataOwner:         company.DataOwner,
		Notes:             company.Notes,
		IsActive:          company.IsActive,
		OfficeLatitude:    company.OfficeLatitude,
		OfficeLongitude:   company.OfficeLongitude,
		Picture:           company.Picture,
		Shifts:            shiftResponses,
		CreatedAt:         company.CreatedAt,
		UpdatedAt:         company.UpdatedAt,
	}

	return resp, nil
}

// Helpers
func ptrString(s string) *string {
	return &s
}

func (s *CompanyService) UpdateCompany(userID, companyID uuid.UUID, req dto.UpdateCompanyProfileRequest) (*dto.CompanyProfileResponse, error) {
	var resp *dto.CompanyProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var company models.Company
		if err := tx.Where("id = ?", companyID).First(&company).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// === Cek apakah user adalah employee di company ===
		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("unauthorized: user is not part of this company")
		}

		// === Partial update company fields ===
		if req.Name != nil {
			company.Name = *req.Name
		}
		if req.PhoneNumber != nil {
			company.PhoneNumber = *req.PhoneNumber
		}
		if req.EmailAddress != nil {
			company.EmailAddress = req.EmailAddress
		}
		if req.Website != nil {
			company.Website = req.Website
		}
		if req.NPWP != nil {
			company.NPWP = req.NPWP
		}
		if req.BusinessPermit != nil {
			company.BusinessPermit = req.BusinessPermit
		}
		if req.Industry != nil {
			company.Industry = req.Industry
		}
		if req.BusinessCategory != nil {
			company.BusinessCategory = req.BusinessCategory
		}
		if req.FoundedYear != nil {
			company.FoundedYear = req.FoundedYear
		}
		if req.BusinessType != nil {
			company.BusinessType = req.BusinessType
		}
		if req.EmployeeCount != nil {
			company.EmployeeCount = req.EmployeeCount
		}
		if req.AnnualRevenue != nil {
			company.AnnualRevenue = req.AnnualRevenue
		}
		if req.PrimaryContact != nil {
			company.PrimaryContact = req.PrimaryContact
		}
		if req.SocialMedia != nil {
			data, _ := json.Marshal(req.SocialMedia)
			company.SocialMedia = datatypes.JSON(data)
		}
		if req.CustomerStatus != nil {
			company.CustomerStatus = req.CustomerStatus
		}
		if req.CommunicationPref != nil {
			company.CommunicationPref = req.CommunicationPref
		}
		if req.Keywords != nil {
			company.Keywords = req.Keywords
		}
		if req.RegionCode != nil {
			company.RegionCode = req.RegionCode
		}
		if req.DataSource != nil {
			company.DataSource = req.DataSource
		}
		if req.DataOwner != nil {
			company.DataOwner = req.DataOwner
		}
		if req.Notes != nil {
			company.Notes = req.Notes
		}
		if req.IsActive != nil {
			company.IsActive = *req.IsActive
		}

		// === Picture update (upload ke MinIO) ===
		if req.Picture != nil {
			data, err := base64.StdEncoding.DecodeString(*req.Picture)
			if err != nil {
				return fmt.Errorf("invalid picture data: %w", err)
			}

			filename := fmt.Sprintf("company/%s/%d.png", company.ID.String(), time.Now().UnixNano())

			_, err = database.MinioClient.PutObject(
				context.Background(),
				config.Cfg.MinioBucket,
				filename,
				bytes.NewReader(data),
				int64(len(data)),
				minio.PutObjectOptions{ContentType: "image/png"},
			)
			if err != nil {
				return fmt.Errorf("failed upload to minio: %w", err)
			}

			// Simpan URL publik
			company.Picture = ptrString(fmt.Sprintf("%s/%s/%s",
				config.Cfg.MinioPublicURL,
				config.Cfg.MinioBucket,
				filename,
			))
		}

		// === Update shifts kalau ada di request ===
		if req.Shifts != nil {
			// Hapus semua shift lama
			if err := tx.Where("company_id = ?", company.ID).Delete(&models.CompanyShift{}).Error; err != nil {
				return fmt.Errorf("failed to clear old shifts: %w", err)
			}

			// Insert shift baru (simpan sebagai string "HH:mm")
			for _, shiftReq := range *req.Shifts {
				if _, err := time.Parse("15:04", shiftReq.StartTime); err != nil {
					return fmt.Errorf("invalid startTime format (must be HH:mm): %w", err)
				}
				if _, err := time.Parse("15:04", shiftReq.EndTime); err != nil {
					return fmt.Errorf("invalid endTime format (must be HH:mm): %w", err)
				}

				shift := models.CompanyShift{
					ID:        uuid.New(),
					CompanyID: company.ID,
					Name:      shiftReq.Name,
					StartTime: shiftReq.StartTime, // langsung string
					EndTime:   shiftReq.EndTime,   // langsung string
				}

				if err := tx.Create(&shift).Error; err != nil {
					return fmt.Errorf("failed to create shift: %w", err)
				}
			}
		}

		// Simpan perubahan company
		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update company: %w", err)
		}

		// Logging
		logMsg := fmt.Sprintf("update company profile by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// Prepare response
		var social []string
		_ = json.Unmarshal(company.SocialMedia, &social)

		// Ambil shifts terbaru
		var shifts []models.CompanyShift
		if err := tx.Where("company_id = ?", company.ID).Find(&shifts).Error; err != nil {
			return fmt.Errorf("failed to load shifts: %w", err)
		}

		var shiftResponses []dto.CompanyShiftResponse
		for _, sh := range shifts {
			shiftResponses = append(shiftResponses, dto.CompanyShiftResponse{
				ID:        sh.ID,
				Name:      sh.Name,
				StartTime: sh.StartTime, // sudah string
				EndTime:   sh.EndTime,   // sudah string
				CreatedAt: sh.CreatedAt,
				UpdatedAt: sh.UpdatedAt,
			})
		}

		resp = &dto.CompanyProfileResponse{
			ID:                company.ID,
			Name:              company.Name,
			Address:           company.Address,
			PhoneNumber:       company.PhoneNumber,
			EmailAddress:      company.EmailAddress,
			Website:           company.Website,
			NPWP:              company.NPWP,
			BusinessPermit:    company.BusinessPermit,
			Industry:          company.Industry,
			BusinessCategory:  company.BusinessCategory,
			FoundedYear:       company.FoundedYear,
			BusinessType:      company.BusinessType,
			EmployeeCount:     company.EmployeeCount,
			AnnualRevenue:     company.AnnualRevenue,
			PrimaryContact:    company.PrimaryContact,
			SocialMedia:       social,
			CustomerStatus:    company.CustomerStatus,
			CommunicationPref: company.CommunicationPref,
			Keywords:          company.Keywords,
			RegionCode:        company.RegionCode,
			DataSource:        company.DataSource,
			DataOwner:         company.DataOwner,
			Notes:             company.Notes,
			IsActive:          company.IsActive,
			OfficeLatitude:          company.OfficeLatitude,
			OfficeLongitude:         company.OfficeLongitude,
			Picture:           company.Picture,
			Shifts:            shiftResponses,
			CreatedAt:         company.CreatedAt,
			UpdatedAt:         company.UpdatedAt,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}
