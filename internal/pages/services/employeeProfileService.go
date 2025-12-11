package services

import (
	"context"
	"encoding/json"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type EmployeeProfileServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	DataEmployeeProfile(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.EmployeeProfileResponse, error)
	UpdateEmployeeProfile(userID, companyProfileID uuid.UUID, req *dto.UpdateEmployeeProfileRequest, ipAddress string) (*dto.EmployeeProfileResponse, error)
}

type EmployeeProfileService struct {
	DB *gorm.DB
}

func NewEmployeeProfileService(db *gorm.DB) EmployeeProfileServiceInterface {
	return &EmployeeProfileService{
		DB: db,
	}
}

func (s *EmployeeProfileService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func stringValue(ptr *string) string {
	if ptr != nil {
		return *ptr
	}
	return ""
}

func float64Value(ptr *float64) float64 {
	if ptr != nil {
		return *ptr
	}
	return 0
}

func timeToString(ptr *time.Time) string {
	if ptr != nil {
		return ptr.Format("31 Januari 2006")
	}
	return ""
}

func (s *EmployeeProfileService) UpdateEmployeeProfile(userID, companyProfileID uuid.UUID, req *dto.UpdateEmployeeProfileRequest, ipAddress string) (*dto.EmployeeProfileResponse, error) {

	ctx := context.Background()
	var employee models.Employee

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("User").
			Preload("Department").
			Preload("Role").
			Preload("Shift").
			First(&employee, "user_id = ? AND company_profile_id = ?", userID, companyProfileID).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if req.Picture != nil {
			uploadRes, err := utils.UploadFileToMinio(ctx, req.Picture, "employee-profile")
			if err != nil {
				return fmt.Errorf("failed to upload picture: %w", err)
			}
			employee.Picture = &uploadRes.ObjectName
		}

		updateString := func(dst *string, src *string) {
			if src != nil {
				*dst = *src
			}
		}
		updateFloat := func(dst *float64, src *float64) {
			if src != nil {
				*dst = *src
			}
		}
		updateTime := func(dst **time.Time, src *time.Time) {
			if src != nil {
				*dst = src
			}
		}

		updateString(&employee.FullName, req.FullName)
		updateString(employee.BirthPlace, req.BirthPlace)
		updateTime(&employee.BirthDate, req.BirthDate)
		updateString(employee.Gender, req.Gender)
		updateString(employee.KTPNumber, req.KTPNumber)
		updateString(employee.NPWPNumber, req.NPWPNumber)
		updateString(employee.MaritalStatus, req.MaritalStatus)
		updateString(employee.Citizenship, req.Citizenship)
		updateString(employee.Religion, req.Religion)
		updateString(employee.Address, req.Address)
		updateString(employee.DomicileAddress, req.DomicileAddress)
		updateString(employee.BloodType, req.BloodType)

		updateString(employee.PhoneNumber, req.PhoneNumber)
		updateString(employee.EmergencyPhone, req.EmergencyPhone)

		updateString(employee.LastEducation, req.LastEducation)
		updateString(employee.EducationInstitute, req.EducationInstitute)
		updateString(employee.Major, req.Major)
		updateString(employee.GraduationYear, req.GraduationYear)

		if req.CertificationJSON != nil && *req.CertificationJSON != "" {
			var certs []dto.Certification
			if err := json.Unmarshal([]byte(*req.CertificationJSON), &certs); err == nil {
				b, _ := json.Marshal(certs)
				tmp := datatypes.JSON(b)
				employee.Certification = &tmp
			}
		}

		updateString(employee.SpouseName, req.SpouseName)
		if req.ChildrenJSON != nil && *req.ChildrenJSON != "" {
			var children []dto.Children
			if err := json.Unmarshal([]byte(*req.ChildrenJSON), &children); err == nil {
				b, _ := json.Marshal(children)
				tmp := datatypes.JSON(b)
				employee.Children = &tmp
			}
		}

		updateString(employee.BPJSForHealth, req.BPJSForHealth)
		updateString(employee.BPJSForWork, req.BPJSForWork)
		updateString(employee.Height, req.Height)
		updateString(employee.Weight, req.Weight)
		updateString(employee.DiseaseHistory, req.DiseaseHistory)
		updateTime(&employee.LastMedicalCheck, req.LastMedicalCheck)

		updateString(employee.BankAccountNumber, req.BankAccountNumber)
		updateString(employee.BankName, req.BankName)
		updateString(employee.BankAccountName, req.BankAccountName)
		updateString(employee.TaxStatus, req.TaxStatus)
		updateFloat(employee.BasicSalary, req.BasicSalary)
		updateFloat(employee.Allowances, req.Allowances)
		updateFloat(employee.TotalIncome, req.TotalIncome)

		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, "Update Employee Profile", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	pictureURL := ""
	if employee.Picture != nil {
		objectName := *employee.Picture
		if strings.Contains(objectName, "/") && !strings.HasPrefix(objectName, "employee-profile") {
			objectName = filepath.Join("employee-profile", filepath.Base(objectName))
		}
		url, genErr := utils.GeneratePresignedURL(ctx, objectName, 1*time.Hour)
		if genErr == nil {
			pictureURL = url
		} else {
			fmt.Printf("[WARN] Failed generate presigned url: %v\n", genErr)
		}
	}

	var certs []dto.Certification
	var children []dto.Children

	if employee.Certification != nil {
		_ = json.Unmarshal([]byte(*employee.Certification), &certs)
	}

	if employee.Children != nil {
		_ = json.Unmarshal([]byte(*employee.Children), &children)
	}

	resp := &dto.EmployeeProfileResponse{
		ID:                 employee.ID.String(),
		Picture:            pictureURL,
		FullName:           employee.FullName,
		BirthPlace:         stringValue(employee.BirthPlace),
		BirthDate:          timeToString(employee.BirthDate),
		Gender:             stringValue(employee.Gender),
		KTPNumber:          stringValue(employee.KTPNumber),
		NPWPNumber:         stringValue(employee.NPWPNumber),
		MaritalStatus:      stringValue(employee.MaritalStatus),
		Citizenship:        stringValue(employee.Citizenship),
		Religion:           stringValue(employee.Religion),
		Address:            stringValue(employee.Address),
		DomicileAddress:    stringValue(employee.DomicileAddress),
		BloodType:          stringValue(employee.BloodType),
		IDCardNumber:       stringValue(employee.IDCardNumber),
		JoinedDate:         timeToString(employee.JoinedDate),
		EmploymentStatus:   employee.EmploymentStatus,
		ResignDate:         timeToString(employee.ResignDate),
		Status:             employee.Status,
		PhoneNumber:        stringValue(employee.PhoneNumber),
		EmergencyPhone:     stringValue(employee.EmergencyPhone),
		LastEducation:      stringValue(employee.LastEducation),
		EducationInstitute: stringValue(employee.EducationInstitute),
		Major:              stringValue(employee.Major),
		GraduationYear:     stringValue(employee.GraduationYear),
		Certification:      certs,
		SpouseName:         stringValue(employee.SpouseName),
		Children:           children,
		BPJSForHealth:      stringValue(employee.BPJSForHealth),
		BPJSForWork:        stringValue(employee.BPJSForWork),
		Height:             stringValue(employee.Height),
		Weight:             stringValue(employee.Weight),
		DiseaseHistory:     stringValue(employee.DiseaseHistory),
		LastMedicalCheck:   timeToString(employee.LastMedicalCheck),
		BankAccountNumber:  stringValue(employee.BankAccountNumber),
		BankName:           stringValue(employee.BankName),
		BankAccountName:    stringValue(employee.BankAccountName),
		TaxStatus:          stringValue(employee.TaxStatus),
		BasicSalary:        float64Value(employee.BasicSalary),
		Allowances:         float64Value(employee.Allowances),
		TotalIncome:        float64Value(employee.TotalIncome),
	}

	if employee.Department != nil {
		resp.Department = dto.DepartmentPayload{
			ID:   employee.Department.ID.String(),
			Name: employee.Department.Name,
		}
	}
	if employee.Role != nil {
		resp.Role = dto.RolePermissionPayload{
			ID:   employee.Role.ID.String(),
			Name: employee.Role.Name,
		}
	}
	if employee.Shift != nil {
		resp.Shift = dto.ShiftInfo{
			ID:        employee.Shift.ID.String(),
			ShiftName: employee.Shift.ShiftName,
		}
	}

	return resp, nil
}

func (s *EmployeeProfileService) DataEmployeeProfile(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.EmployeeProfileResponse, error) {
	var employee models.Employee

	tx := s.DB.WithContext(ctx).Model(&models.Employee{}).Where("company_profile_id = ?", companyProfileID)
	if err := tx.Preload("Role").
		Preload("Department").
		Preload("Shift").
		Preload("User").
		First(&employee, "user_id = ? AND company_profile_id = ?", userID, companyProfileID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("employee not found")
		}
		return nil, fmt.Errorf("failed to query employee: %w", err)
	}

	var certs []dto.Certification
	var children []dto.Children

	if employee.Certification != nil {
		_ = json.Unmarshal(*employee.Certification, &certs)
	}

	if employee.Children != nil {
		_ = json.Unmarshal(*employee.Children, &children)
	}

	pictureURL := ""
	if employee.Picture != nil {
		objectName := *employee.Picture
		if strings.Contains(objectName, "/") && !strings.HasPrefix(objectName, "employee-profile") {
			objectName = filepath.Join("employee-profile", filepath.Base(objectName))
		}
		url, genErr := utils.GeneratePresignedURL(ctx, objectName, 1*time.Hour)
		if genErr == nil {
			pictureURL = url
		} else {
			fmt.Printf("[WARN] Failed generate presigned url: %v\n", genErr)
		}
	}

	// === Bangun response ===
	resp := &dto.EmployeeProfileResponse{
		ID:              employee.ID.String(),
		Picture:         pictureURL,
		FullName:        employee.FullName,
		BirthPlace:      stringValue(employee.BirthPlace),
		BirthDate:       timeToString(employee.BirthDate),
		Gender:          stringValue(employee.Gender),
		KTPNumber:       stringValue(employee.KTPNumber),
		NPWPNumber:      stringValue(employee.NPWPNumber),
		MaritalStatus:   stringValue(employee.MaritalStatus),
		Citizenship:     stringValue(employee.Citizenship),
		Religion:        stringValue(employee.Religion),
		Address:         stringValue(employee.Address),
		DomicileAddress: stringValue(employee.DomicileAddress),
		BloodType:       stringValue(employee.BloodType),

		IDCardNumber:     stringValue(employee.IDCardNumber),
		JoinedDate:       timeToString(employee.JoinedDate),
		EmploymentStatus: employee.EmploymentStatus,
		ResignDate:       timeToString(employee.ResignDate),
		Status:           employee.Status,

		PhoneNumber:    stringValue(employee.PhoneNumber),
		EmergencyPhone: stringValue(employee.EmergencyPhone),

		LastEducation:      stringValue(employee.LastEducation),
		EducationInstitute: stringValue(employee.EducationInstitute),
		Major:              stringValue(employee.Major),
		GraduationYear:     stringValue(employee.GraduationYear),
		Certification:      certs,

		SpouseName: stringValue(employee.SpouseName),
		Children:   children,

		BPJSForHealth:    stringValue(employee.BPJSForHealth),
		BPJSForWork:      stringValue(employee.BPJSForWork),
		Height:           stringValue(employee.Height),
		Weight:           stringValue(employee.Weight),
		DiseaseHistory:   stringValue(employee.DiseaseHistory),
		LastMedicalCheck: timeToString(employee.LastMedicalCheck),

		BankAccountNumber: stringValue(employee.BankAccountNumber),
		BankName:          stringValue(employee.BankName),
		BankAccountName:   stringValue(employee.BankAccountName),
		TaxStatus:         stringValue(employee.TaxStatus),
		BasicSalary:       float64Value(employee.BasicSalary),
		Allowances:        float64Value(employee.Allowances),
		TotalIncome:       float64Value(employee.TotalIncome),
	}

	if employee.Role != nil {
		resp.Role = dto.RolePermissionPayload{
			ID:   employee.Role.ID.String(),
			Name: employee.Role.Name,
		}
	}
	if employee.Department != nil {
		resp.Department = dto.DepartmentPayload{
			ID:   employee.Department.ID.String(),
			Name: employee.Department.Name,
		}
	}
	if employee.Shift != nil {
		resp.Shift = dto.ShiftInfo{
			ID:        employee.Shift.ID.String(),
			ShiftName: employee.Shift.ShiftName,
			ShiftStartTime: employee.Shift.ShiftStartTime.Format("15:04:05"), 
			ShiftEndTime: employee.Shift.ShiftEndTime.Format("15:04:05"),
		}
	}

	return resp, nil
}
