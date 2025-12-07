package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"strings"
	"time"

	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type EmployeeManagementServiceInterface interface {
	CreateEmployee(userID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error)
	UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error)
	DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error

	DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error)
	DetailEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.EmployeeDetailResponse, error)

	GenerateEmployeeTemplate(userID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error)
	ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error)
	ExportEmployees(ctx context.Context, companyProfileID uuid.UUID) (*bytes.Buffer, error)
	SearchEmployees(userID, companyProfileID uuid.UUID, searchQuery string) (*dto.DataEmployee, error)
}

type EmployeeManagementService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewEmployeeManagementService(
	db *gorm.DB,
	enforcer *casbin.Enforcer,
) EmployeeManagementServiceInterface {
	return &EmployeeManagementService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *EmployeeManagementService) CreateEmployee(userID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error) {
	var (
		emailToSend   string
		emailBody     string
		needSendEmail bool
		resp          *dto.EmployeePayload
	)

	ctx := context.Background()

	req.FullName = helpers.ToTitleCase(req.FullName)
	if req.EmploymentStatus != "" {
		req.EmploymentStatus = helpers.ToTitleCase(req.EmploymentStatus)
	}

	if strings.TrimSpace(req.FullName) == "" {
		return nil, fmt.Errorf("full name is required")
	}
	if strings.TrimSpace(req.Email) == "" {
		return nil, fmt.Errorf("email is required")
	}
	if strings.TrimSpace(req.DepartmentID) == "" {
		return nil, fmt.Errorf("departmentId is required")
	}
	if strings.TrimSpace(req.RoleID) == "" {
		return nil, fmt.Errorf("roleId is required")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// FETCH COMPANY
		var companyProfile models.CompanyProfile
		if err := tx.WithContext(ctx).First(&companyProfile, "id = ?", companyProfileID).Error; err != nil {
			return fmt.Errorf("company profile not found: %w", err)
		}

		// FETCH ROLE
		roleID, err := uuid.Parse(req.RoleID)
		if err != nil {
			return fmt.Errorf("invalid roleId")
		}
		var role models.Role
		if err := tx.WithContext(ctx).First(&role, "id = ?", roleID).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		// FETCH DEPARTMENT
		deptID, err := uuid.Parse(req.DepartmentID)
		if err != nil {
			return fmt.Errorf("invalid departmentId")
		}
		var department models.Department
		if err := tx.WithContext(ctx).First(&department, "id = ?", deptID).Error; err != nil {
			return fmt.Errorf("department not found: %w", err)
		}

		// CEK EMAIL EXISTING USER
		var existingUser models.User
		if err := tx.WithContext(ctx).Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
			return fmt.Errorf("user with email %s already exists", req.Email)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to query user: %w", err)
		}

		// CREATE USER
		defaultPassword := "passwordhcmosi"
		user := &models.User{
			ID:               uuid.New(),
			Email:            req.Email,
			Password:         defaultPassword,
			PasswordDefault:  defaultPassword,
			IsVerified:       true,
			NeedsProfile:     false,
			CompanyProfileID: &companyProfileID,
			CreatedAt:        time.Now(),
		}
		if err := tx.WithContext(ctx).Create(user).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		emailToSend = req.Email
		emailBody = utils.GenerateEmployeeEmail(req.FullName, req.Email, defaultPassword)
		needSendEmail = true

		// CREATE EMPLOYEE
		var joinedDate *time.Time
		if !req.JoinedDate.IsZero() {
			joinedDate = &req.JoinedDate
		}
		employee := &models.Employee{
			ID:               uuid.New(),
			UserID:           user.ID,
			CompanyProfileID: companyProfileID,
			IDCardNumber:     req.IDCardNumber,
			FullName:         req.FullName,
			DepartmentID:     &deptID,
			RoleID:           role.ID,
			EmploymentStatus: req.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           "Active",
			CreatedAt:        time.Now(),
		}
		if err := tx.WithContext(ctx).Create(employee).Error; err != nil {
			return fmt.Errorf("failed to create employee: %w", err)
		}

		joined := ""
		if employee.JoinedDate != nil {
			joined = helpers.DateFormat(*employee.JoinedDate)
		}

		resp = &dto.EmployeePayload{
			ID:               employee.ID.String(),
			CompanyName:      companyProfile.Name,
			Email:            user.Email,
			PasswordDefault:  user.PasswordDefault,
			IsVerified:       user.IsVerified,
			IDCardNumber:     helpers.SafeStringPtr(employee.IDCardNumber),
			FullName:         employee.FullName,
			DepartmentName:   department.Name,
			RoleName:         role.Name,
			EmploymentStatus: employee.EmploymentStatus,
			JoinedDate:       joined,
			Status:           employee.Status,
		}

		// LOG ACTION
		action := fmt.Sprintf("Membuat data karyawan baru dengan nama '%s'", req.FullName)
		return utils.LogAction(tx, userID, companyProfileID, action, ipAddress)
	})

	if err != nil {
		return nil, err
	}

	// SEND EMAIL ASYNC
	if needSendEmail {
		go func() {
			if err := utils.SendEmail(emailToSend, "Akun Anda berhasil dibuat", emailBody); err != nil {
				log.Printf("[WARN] Failed to send email to %s: %v", emailToSend, err)
			}
		}()
	}

	return resp, nil
}

func (s *EmployeeManagementService) UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeRequest, ipAddress string) (*dto.EmployeePayload, error) {

	var resp *dto.EmployeePayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// === Ambil employee + relasi lengkap ===
		var employee models.Employee
		if err := tx.
			Preload("User").
			Preload("Department").
			Preload("Role").
			Preload("Shift").
			Where("id = ? AND company_profile_id = ?", employeeID, companyProfileID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if employee.User == nil {
			return fmt.Errorf("associated user not found for employee")
		}

		// ============================================
		// =========== UPDATE EMAIL USER ================
		// ============================================
		if req.Email != "" && req.Email != employee.User.Email {

			var existingUser models.User
			if err := tx.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
				if existingUser.ID != employee.UserID {
					return fmt.Errorf("email %s already in use", req.Email)
				}
			}

			if err := tx.Model(&employee.User).
				Update("email", req.Email).Error; err != nil {
				return fmt.Errorf("failed update email: %w", err)
			}

			employee.User.Email = req.Email
		}

		// === Update verified ===
		if req.IsVerified != nil {
			if err := tx.Model(&employee.User).
				Update("is_verified", *req.IsVerified).Error; err != nil {
				return fmt.Errorf("failed update verification: %w", err)
			}
			employee.User.IsVerified = *req.IsVerified
		}

		// ============================================
		// =========== UPDATE DEPARTMENT ===============
		// ============================================
		var department *models.Department
		if req.DepartmentID != "" {
			deptID, err := uuid.Parse(req.DepartmentID)
			if err != nil {
				return fmt.Errorf("invalid departmentId")
			}

			var dept models.Department
			if err := tx.Where("id = ?", deptID).First(&dept).Error; err != nil {
				return fmt.Errorf("department not found")
			}

			employee.DepartmentID = &deptID
			department = &dept
		} else {
			department = employee.Department
		}

		// ============================================
		// =============== UPDATE ROLE =================
		// ============================================
		var role *models.Role
		if req.RoleID != "" {
			roleID, err := uuid.Parse(req.RoleID)
			if err != nil {
				return fmt.Errorf("invalid roleId")
			}

			var rl models.Role
			if err := tx.Where("id = ?", roleID).First(&rl).Error; err != nil {
				return fmt.Errorf("role not found")
			}

			employee.RoleID = roleID
			role = &rl
		} else {
			role = employee.Role
		}

		// ============================================
		// ========== UPDATE FIELD LAINNYA =============
		// ============================================
		if req.IDCardNumber != nil {
			employee.IDCardNumber = req.IDCardNumber
		}

		if req.FullName != "" {
			employee.FullName = helpers.ToTitleCase(req.FullName)
		}

		if req.EmploymentStatus != "" {
			employee.EmploymentStatus = req.EmploymentStatus
		}

		if req.Status != "" {
			employee.Status = req.Status
		}

		if !req.JoinedDate.IsZero() {
			employee.JoinedDate = &req.JoinedDate
		}

		employee.UpdatedAt = time.Now()

		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		// === Ambil company untuk payload ===
		var company models.CompanyProfile
		if err := tx.Where("id = ?", companyProfileID).First(&company).Error; err != nil {
			return fmt.Errorf("failed to load company profile")
		}

		// === Shift Data ===
		var shiftInfo *dto.ShiftInfo
		if employee.ShiftID != nil && employee.Shift != nil {
			var dayOfWeek []int
			if employee.Shift.DayOfWeek != nil {
				_ = json.Unmarshal(employee.Shift.DayOfWeek, &dayOfWeek)
			}

			shiftInfo = &dto.ShiftInfo{
				ID:           employee.Shift.ID.String(),
				ShiftName:    employee.Shift.ShiftName,
				ShiftTime:    fmt.Sprintf("%s - %s", employee.Shift.StartTime, employee.Shift.EndTime),
				IsNightShift: employee.Shift.IsNightShift,
				DayOfWeek:    dayOfWeek,
			}
		}

		// === Format Joined Date ===
		joined := ""
		if employee.JoinedDate != nil {
			joined = helpers.DateFormat(*employee.JoinedDate)
		}

		var deptNamePtr *string
		if department != nil {
			deptNamePtr = &department.Name
		}

		var roleNamePtr *string
		if role != nil {
			roleNamePtr = &role.Name
		}

		resp = &dto.EmployeePayload{
			ID:               employee.ID.String(),
			CompanyName:      company.Name,
			Email:            employee.User.Email,
			IsVerified:       employee.User.IsVerified,
			IDCardNumber:     helpers.SafeStringPtr(employee.IDCardNumber),
			FullName:         employee.FullName,
			DepartmentName:   helpers.SafeStringPtr(deptNamePtr),
			RoleName:         helpers.SafeStringPtr(roleNamePtr),
			EmploymentStatus: employee.EmploymentStatus,
			JoinedDate:       joined,
			Status:           employee.Status,
			Shifts:           shiftInfo,
			PhoneNumber:      helpers.SafeStringPtr(employee.PhoneNumber),
			Picture:          helpers.SafeStringPtr(employee.Picture),
		}

		return utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Edit Pegawai '%s'", employee.FullName), ipAddress)
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *EmployeeManagementService) DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error {
    ctx := context.Background()

    return s.DB.Transaction(func(tx *gorm.DB) error {

        // ============================
        // Ambil employee + User
        // ============================
        var employee models.Employee
        if err := tx.WithContext(ctx).
            Preload("User").
            First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {

            if errors.Is(err, gorm.ErrRecordNotFound) {
                return fmt.Errorf("employee not found")
            }
            return fmt.Errorf("failed to fetch employee: %w", err)
        }

        // Simpan ID user
        var associatedUserID uuid.UUID
        if employee.User != nil {
            associatedUserID = employee.User.ID
        }

        // ============================
        // Hapus employee
        // ============================
        if err := tx.Delete(&employee).Error; err != nil {
            return fmt.Errorf("failed to delete employee: %w", err)
        }

        // ============================
        // Jika user masih dipakai employee lain, jangan dihapus
        // ============================
        if associatedUserID != uuid.Nil {
            var count int64
            tx.Model(&models.Employee{}).
                Where("user_id = ?", associatedUserID).
                Count(&count)

            if count == 0 {
                // tidak dipakai employee lain → hapus user
                if err := tx.Delete(&models.User{}, "id = ?", associatedUserID).Error; err != nil {
                    return fmt.Errorf("failed to delete associated user: %w", err)
                }
            }
        }

        // ============================
        // Log action
        // ============================
        action := fmt.Sprintf("Menghapus pegawai '%s'", employee.FullName)
        if err := utils.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
            return fmt.Errorf("failed to log action: %w", err)
        }

        return nil
    })
}

// func (s *EmployeeManagementService) DeleteEmployee(ctx context.Context, userID uuid.UUID, companyProfileID uuid.UUID, employeeID uuid.UUID, ipAddress string) error {

// 	return s.DB.Transaction(func(tx *gorm.DB) error {
// 		// load employee dulu
// 		emp, err := s.EmployeeRepo.FindByID(ctx, employeeID, companyProfileID)
// 		if err != nil {
// 			if errors.Is(err, gorm.ErrRecordNotFound) {
// 				return errors.New("employee not found")
// 			}
// 			return err
// 		}

// 		// hapus semua relasi
// 		if err := s.AttendanceRepo.DeleteByEmployeeID(ctx, emp.ID); err != nil {
// 			return err
// 		}
// 		if err := s.WorkLeaveRepo.DeleteByEmployeeID(ctx, emp.ID); err != nil {
// 			return err
// 		}
// 		if err := s.EmployeeShiftRepo.DeleteByEmployeeID(ctx, emp.ID); err != nil {
// 			return err
// 		}
// 		if err := s.WorkPlanTaskRepo.DeleteByCreatorID(ctx, emp.ID); err != nil {
// 			return err
// 		}
// 		if err := s.LeaveTicketRepo.DeleteByEmployeeID(ctx, emp.ID); err != nil {
// 			return err
// 		}

// 		// hapus user terkait (optional)
// 		if emp.UserID != uuid.Nil {
// 			if err := s.UserRepo.Delete(ctx, emp.UserID); err != nil {
// 				return err
// 			}
// 		}

// 		// hapus employee
// 		if err := s.EmployeeRepo.Delete(ctx, emp.ID); err != nil {
// 			return err
// 		}

// 		return nil
// 	})
// }

func (s *EmployeeManagementService) DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error) {

	var employees []models.Employee

	// ==============================
	// Ambil data employee lengkap
	// ==============================
	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("CompanyProfile").
		Preload("EmployeeShifts.Shift").
		Where("company_profile_id = ?", companyProfileID).
		Find(&employees).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}

	// ==============================
	// Build Response
	// ==============================
	responses := make([]dto.EmployeePayload, 0, len(employees))

	for _, emp := range employees {

		// ---------- Shift Info ----------
		var shiftData *dto.ShiftInfo

		for _, empShift := range emp.EmployeeShifts {
			if empShift.IsActive && empShift.Shift != nil {
				shift := empShift.Shift

				var dayOfWeek []int
				if shift.DayOfWeek != nil {
					_ = json.Unmarshal(shift.DayOfWeek, &dayOfWeek)
				}

				shiftData = &dto.ShiftInfo{
					ID:        shift.ID.String(),
					ShiftName: shift.ShiftName,
					ShiftTime: fmt.Sprintf("%s - %s", shift.StartTime, shift.EndTime),
					DayOfWeek: dayOfWeek,
				}
				break
			}
		}

		// ---------- Basic Fields ----------
		deptName := ""
		if emp.Department != nil {
			deptName = emp.Department.Name
		}

		roleName := ""
		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		email := ""
		isVerified := false
		if emp.User != nil {
			email = emp.User.Email
			isVerified = emp.User.IsVerified
		}

		idCard, phone, picture := "", "", ""
		if emp.IDCardNumber != nil {
			idCard = *emp.IDCardNumber
		}
		if emp.PhoneNumber != nil {
			phone = *emp.PhoneNumber
		}
		if emp.Picture != nil {
			picture = *emp.Picture
		}

		companyName := ""
		if emp.CompanyProfile != nil {
			companyName = emp.CompanyProfile.Name
		}

		joinedDate := ""
		if emp.JoinedDate != nil {
			joinedDate = helpers.DateFormat(*emp.JoinedDate)
		}

		// ---------- Build Payload ----------
		payload := dto.EmployeePayload{
			ID:               emp.ID.String(),
			CompanyName:      companyName,
			Email:            email,
			IsVerified:       isVerified,
			IDCardNumber:     idCard,
			FullName:         emp.FullName,
			DepartmentName:   deptName,
			RoleName:         roleName,
			EmploymentStatus: emp.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           emp.Status,
			PhoneNumber:      phone,
			Picture:          picture,
			Shifts:           shiftData,
		}

		responses = append(responses, payload)
	}

	// ==============================
	// Return Final Response
	// ==============================
	return &dto.DataEmployee{
		Count: len(responses),
		Data:  responses,
	}, nil
}

func (s *EmployeeManagementService) DetailEmployee(
	ctx context.Context,
	employeeID, companyProfileID uuid.UUID,
) (*dto.EmployeeDetailResponse, error) {

	// ============================
	// Ambil Employee + Semua Relasi
	// ============================
	var emp models.Employee
	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("CompanyProfile").
		Preload("EmployeeShifts.Shift").
		First(&emp, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("employee not found")
		}
		return nil, fmt.Errorf("failed to get employee detail: %w", err)
	}

	// ===========================================
	// Shift Aktif
	// ===========================================
	var shiftData dto.ShiftInfo
	for _, empShift := range emp.EmployeeShifts {
		if empShift.IsActive && empShift.Shift != nil {
			var dayOfWeek []int
			if empShift.Shift.DayOfWeek != nil {
				_ = json.Unmarshal(empShift.Shift.DayOfWeek, &dayOfWeek)
			}

			shiftData = dto.ShiftInfo{
				ID:        empShift.Shift.ID.String(),
				ShiftName: empShift.Shift.ShiftName,
				ShiftTime: fmt.Sprintf("%s - %s", empShift.Shift.StartTime, empShift.Shift.EndTime),
				DayOfWeek: dayOfWeek,
			}
			break
		}
	}

	// ===========================================
	// Department
	// ===========================================
	var dept dto.DepartmentPayload
	if emp.Department != nil {
		dept = dto.DepartmentPayload{
			ID:   emp.Department.ID.String(),
			Name: emp.Department.Name,
		}
	}

	// ===========================================
	// Role
	// ===========================================
	var role dto.RolePermissionPayload
	if emp.Role != nil {
		role = dto.RolePermissionPayload{
			ID:   emp.Role.ID.String(),
			Name: emp.Role.Name,
		}
	}

	// ===========================================
	// Certification & Children (JSON)
	// ===========================================
	var certs []dto.Certification
	if emp.Certification != nil {
		_ = json.Unmarshal([]byte(*emp.Certification), &certs)
	}

	var children []dto.Children
	if emp.Children != nil {
		_ = json.Unmarshal([]byte(*emp.Children), &children)
	}

	// ===========================================
	// Format tanggal
	// ===========================================
	birthDate := ""
	if emp.BirthDate != nil {
		birthDate = helpers.DateFormat(*emp.BirthDate)
	}
	joinedDate := ""
	if emp.JoinedDate != nil {
		joinedDate = helpers.DateFormat(*emp.JoinedDate)
	}
	resignDate := ""
	if emp.ResignDate != nil {
		resignDate = helpers.DateFormat(*emp.ResignDate)
	}
	lastMedicalCheck := ""
	if emp.LastMedicalCheck != nil {
		lastMedicalCheck = helpers.DateFormat(*emp.LastMedicalCheck)
	}

	// ===========================================
	// Response Final
	// ===========================================
	resp := dto.EmployeeDetailResponse{
		ID: emp.ID.String(),

		// INFORMASI PRIBADI
		Picture:         helpers.SafeStringPtr(emp.Picture),
		FullName:        emp.FullName,
		BirthPlace:      helpers.SafeStringPtr(emp.BirthPlace),
		BirthDate:       birthDate,
		Gender:          helpers.SafeStringPtr(emp.Gender),
		KTPNumber:       helpers.SafeStringPtr(emp.KTPNumber),
		NPWPNumber:      helpers.SafeStringPtr(emp.NPWPNumber),
		MaritalStatus:   helpers.SafeStringPtr(emp.MaritalStatus),
		Citizenship:     helpers.SafeStringPtr(emp.Citizenship),
		Religion:        helpers.SafeStringPtr(emp.Religion),
		Address:         helpers.SafeStringPtr(emp.Address),
		DomicileAddress: helpers.SafeStringPtr(emp.DomicileAddress),
		BloodType:       helpers.SafeStringPtr(emp.BloodType),

		// Pekerjaan
		IDCardNumber:     helpers.SafeStringPtr(emp.IDCardNumber),
		JoinedDate:       joinedDate,
		EmploymentStatus: emp.EmploymentStatus,
		ResignDate:       resignDate,
		Status:           emp.Status,
		Department:       dept,
		Role:             role,
		Shift:            shiftData,

		// Kontak
		PhoneNumber:    helpers.SafeStringPtr(emp.PhoneNumber),
		EmergencyPhone: helpers.SafeStringPtr(emp.EmergencyPhone),

		// Pendidikan
		LastEducation:      helpers.SafeStringPtr(emp.LastEducation),
		EducationInstitute: helpers.SafeStringPtr(emp.EducationInstitute),
		Major:              helpers.SafeStringPtr(emp.Major),
		GraduationYear:     helpers.SafeStringPtr(emp.GraduationYear),
		Certification:      certs,

		// Keluarga
		SpouseName: helpers.SafeStringPtr(emp.SpouseName),
		Children:   children,

		// Kesehatan
		BPJSForHealth:    helpers.SafeStringPtr(emp.BPJSForHealth),
		BPJSForWork:      helpers.SafeStringPtr(emp.BPJSForWork),
		Height:           helpers.SafeStringPtr(emp.Height),
		Weight:           helpers.SafeStringPtr(emp.Weight),
		DiseaseHistory:   helpers.SafeStringPtr(emp.DiseaseHistory),
		LastMedicalCheck: lastMedicalCheck,

		// Keuangan
		BankAccountNumber: helpers.SafeStringPtr(emp.BankAccountNumber),
		BankName:          helpers.SafeStringPtr(emp.BankName),
		BankAccountName:   helpers.SafeStringPtr(emp.BankAccountName),
		TaxStatus:         helpers.SafeStringPtr(emp.TaxStatus),
		BasicSalary:       helpers.FormatRupiah(emp.BasicSalary),
		Allowances:        helpers.FormatRupiah(emp.Allowances),
		TotalIncome:       helpers.FormatRupiah(emp.TotalIncome),
	}

	return &resp, nil
}


func (s *EmployeeManagementService) GenerateEmployeeTemplate(userID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "EmployeeTemplate"

	illegalChars := []rune{':', '\\', '/', '?', '*', '[', ']'}
	for _, ch := range illegalChars {
		if strings.ContainsRune(sheet, ch) {
			return nil, fmt.Errorf("invalid sheet name: contains illegal character '%c'", ch)
		}
	}

	index, err := f.NewSheet(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to create new sheet: %w", err)
	}
	f.SetActiveSheet(index)

	if f.GetSheetName(0) == "Sheet1" {
		if err := f.DeleteSheet("Sheet1"); err != nil {
			fmt.Printf("[WARN] failed to delete Sheet1: %v\n", err)
		}
	}

	var (
		departments []models.Department
		roles       []models.Role
		employee    models.Employee
	)

	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&departments).Error; err != nil {
			return fmt.Errorf("failed to load departments: %w", err)
		}
		if err := tx.Where("company_profile_id = ?", companyProfileID).Find(&roles).Error; err != nil {
			return fmt.Errorf("failed to load roles: %w", err)
		}

		if err := tx.First(&employee, "id = ? AND company_profile_id = ?", userID, companyProfileID).Error; err != nil {
			employee.FullName = "Unknown"
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "Downloaded employee template", ipAddress); err != nil {
			fmt.Printf("[WARN] failed to log action: %v\n", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	headers := []string{
		"Email",
		"IDCardNumber",
		"FullName",
		"DepartmentName",
		"RoleName",
		"EmploymentStatus",
		"JoinedDate (dd/mm/yyyy)",
	}

	for i, h := range headers {
		col := string(rune('A' + i))
		cell := col + "1"
		_ = f.SetCellValue(sheet, cell, h)
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{
				Type:    "pattern",
				Color:   []string{"#DCE6F1"},
				Pattern: 1,
			},
			Alignment: &excelize.Alignment{Horizontal: "center"},
		})
		_ = f.SetCellStyle(sheet, cell, cell, style)
	}

	example := []interface{}{
		"example@email.com",
		"EMP-0123",
		"John Doe",
		"Human Resource",
		"Staff",
		"Tetap",
		time.Now().Format("02/01/2006"),
	}
	for i, v := range example {
		col := string(rune('A' + i))
		_ = f.SetCellValue(sheet, col+"2", v)
	}

	for i := range headers {
		col := string(rune('A' + i))
		_ = f.SetColWidth(sheet, col, col, 25)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return &buf, nil
}

func (s *EmployeeManagementService) ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error) {

	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}
	defer f.Close()

	sheet := "EmployeeTemplate"
	if !s.sheetExists(f, sheet) {
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("no sheets found in Excel file")
		}
		sheet = sheets[0]
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows: %w", err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("no data found in Excel file")
	}

	var (
		successList []dto.EmployeePayload
		failedRows  []string
	)

	ctx := context.Background()

	// ============================================================
	// 🔥 LOAD DEPARTMENTS TANPA REPOSITORY
	// ============================================================
	var departments []models.Department
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to load departments: %w", err)
	}

	var roles []models.Role
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to load roles: %w", err)
	}

	// Mapping
	deptMap := map[string]uuid.UUID{}
	for _, d := range departments {
		deptMap[strings.ToLower(strings.TrimSpace(d.Name))] = d.ID
	}

	roleMap := map[string]uuid.UUID{}
	for _, r := range roles {
		roleMap[strings.ToLower(strings.TrimSpace(r.Name))] = r.ID
	}

	// ============================================================
	// 🔥 PROCESS EACH ROW
	// ============================================================
	for i, row := range rows[1:] {

		if len(row) < 7 {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: incomplete data", i+2))
			continue
		}

		email := strings.TrimSpace(row[0])
		idCard := strings.TrimSpace(row[1])
		fullName := strings.TrimSpace(row[2])
		deptName := strings.ToLower(strings.TrimSpace(row[3]))
		roleName := strings.ToLower(strings.TrimSpace(row[4]))
		employmentStatus := strings.TrimSpace(row[5])
		rawDate := strings.TrimSpace(row[6])

		if email == "" || fullName == "" {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: email or full name empty", i+2))
			continue
		}

		deptID, ok := deptMap[deptName]
		if !ok {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d: unknown department '%s'", i+2, row[3]))
			continue
		}

		roleID, ok := roleMap[roleName]
		if !ok {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d: unknown role '%s'", i+2, row[4]))
			continue
		}

		// Parse Tanggal
		var joined time.Time
		if rawDate != "" {
			parsed, err := helpers.ParseExcelDateToTime(rawDate)
			if err != nil {
				failedRows = append(failedRows,
					fmt.Sprintf("Row %d: invalid date '%s'", i+2, rawDate))
				continue
			}
			joined = parsed
		}

		// Build payload → langsung pakai CreateEmployee
		req := dto.EmployeeRequest{
			Email:            email,
			IDCardNumber:     &idCard,
			FullName:         fullName,
			DepartmentID:     deptID.String(),
			RoleID:           roleID.String(),
			EmploymentStatus: employmentStatus,
			JoinedDate:       joined,
		}

		resp, err := s.CreateEmployee(userID, companyProfileID, req, ipAddress)
		if err != nil {
			failedRows = append(failedRows,
				fmt.Sprintf("Row %d failed: %v", i+2, err))
			continue
		}

		successList = append(successList, *resp)
	}

	// Log
	_ = utils.LogAction(
		s.DB,
		userID,
		companyProfileID,
		fmt.Sprintf("Imported %d employees, failed %d", len(successList), len(failedRows)),
		ipAddress,
	)

	return successList, nil
}

// func (s *EmployeeManagementService) ImportEmployees(userID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error) {
// 	f, err := excelize.OpenReader(file)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to read Excel file: %w", err)
// 	}
// 	defer f.Close()

// 	sheet := "EmployeeTemplate"
// 	if !s.sheetExists(f, sheet) {
// 		sheetList := f.GetSheetList()
// 		if len(sheetList) == 0 {
// 			return nil, fmt.Errorf("no sheets found in Excel file")
// 		}
// 		sheet = sheetList[0]
// 		log.Printf("[INFO] Using sheet: %s", sheet)
// 	}

// 	rows, err := f.GetRows(sheet)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to read rows from sheet: %w", err)
// 	}
// 	if len(rows) < 2 {
// 		return nil, fmt.Errorf("no data found in Excel file")
// 	}

// 	var (
// 		successList []dto.EmployeePayload
// 		failedRows  []string
// 	)

// 	// === LOAD DEPARTMENTS ===
// 	var departments []models.Department
// 	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&departments).Error; err != nil {
// 		return nil, fmt.Errorf("failed to load departments: %w", err)
// 	}

// 	// === LOAD ROLES ===
// 	var roles []models.Role
// 	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&roles).Error; err != nil {
// 		return nil, fmt.Errorf("failed to load roles: %w", err)
// 	}

// 	// === MAP NAME → ID ===
// 	deptMap := make(map[string]uuid.UUID)
// 	for _, d := range departments {
// 		deptMap[strings.ToLower(strings.TrimSpace(d.Name))] = d.ID
// 	}

// 	roleMap := make(map[string]uuid.UUID)
// 	for _, r := range roles {
// 		roleMap[strings.ToLower(strings.TrimSpace(r.Name))] = r.ID
// 	}

// 	// === PROCESS ROWS ===
// 	for i, row := range rows[1:] {
// 		if len(row) < 7 {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: incomplete data", i+2))
// 			continue
// 		}

// 		email := strings.TrimSpace(row[0])
// 		idCard := strings.TrimSpace(row[1])
// 		fullName := strings.TrimSpace(row[2])
// 		deptName := strings.ToLower(strings.TrimSpace(row[3]))
// 		roleName := strings.ToLower(strings.TrimSpace(row[4]))
// 		employmentStatus := strings.TrimSpace(row[5])
// 		rawDate := strings.TrimSpace(row[6])

// 		// === VALIDATION ===
// 		if email == "" || fullName == "" {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: email or full name empty", i+2))
// 			continue
// 		}

// 		// === CHECK DEPT NAME EXISTS ===
// 		deptID, ok := deptMap[deptName]
// 		if !ok {
// 			failedRows = append(failedRows,
// 				fmt.Sprintf("Row %d: unknown department name '%s'", i+2, row[3]))
// 			continue
// 		}

// 		// === CHECK ROLE NAME EXISTS ===
// 		roleID, ok := roleMap[roleName]
// 		if !ok {
// 			failedRows = append(failedRows,
// 				fmt.Sprintf("Row %d: unknown role name '%s'", i+2, row[4]))
// 			continue
// 		}

// 		// === PARSE JOINED DATE ===
// 		joinedDate := ""
// 		if rawDate != "" {
// 			if parsed, err := parseExcelDate(rawDate); err == nil {
// 				joinedDate = parsed
// 			} else {
// 				failedRows = append(failedRows, fmt.Sprintf("Row %d: invalid date '%s'", i+2, rawDate))
// 				continue
// 			}
// 		}

// 		// === BUILD REQUEST (NOW USING ID) ===
// 		req := dto.EmployeeRequest{
// 			Email:            email,
// 			IDCardNumber:     &idCard,
// 			FullName:         fullName,
// 			DepartmentID:     deptID.String(), // use ID
// 			RoleID:           roleID.String(), // use ID
// 			EmploymentStatus: employmentStatus,
// 			JoinedDate:       joinedDate,
// 		}

// 		// === CREATE EMPLOYEE ===
// 		resp, err := s.CreateEmployee(userID, companyProfileID, req, ipAddress)
// 		if err != nil {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d failed: %v", i+2, err))
// 			continue
// 		}

// 		if resp != nil {
// 			successList = append(successList, *resp)
// 			log.Printf("[INFO] Row %d imported successfully: %s", i+2, email)
// 		} else {
// 			failedRows = append(failedRows, fmt.Sprintf("Row %d: returned nil response", i+2))
// 		}
// 	}

// 	if err := s.DB.Transaction(func(tx *gorm.DB) error {
// 		action := fmt.Sprintf("Imported %d employees (failed %d)", len(successList), len(failedRows))
// 		return utils.LogAction(tx, userID, companyProfileID, action, ipAddress)
// 	}); err != nil {
// 		log.Printf("[WARN] Failed to log import action: %v", err)
// 	}

// 	if len(failedRows) > 0 {
// 		log.Printf("[WARN] Some rows failed to import:\n%s", strings.Join(failedRows, "\n"))
// 	}

// 	return successList, nil
// }

func (s *EmployeeManagementService) sheetExists(f *excelize.File, name string) bool {
	for _, n := range f.GetSheetList() {
		if n == name {
			return true
		}
	}
	return false
}

func (s *EmployeeManagementService) ExportEmployees(ctx context.Context, companyProfileID uuid.UUID) (*bytes.Buffer, error) {

	f := excelize.NewFile()
	sheet := "Employees"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"Email", "Picture", "Full Name", "Birth Place", "Birth Date", "Gender",
		"KTP Number", "NPWP Number", "Marital Status", "Citizenship", "Religion",
		"Address", "Domicile Address", "Blood Type", "ID Card Number", "Employment Status",
		"Joined Date", "Resign Date", "Status", "Department", "Role", "Shift",
		"Phone Number", "Emergency Phone", "Last Education", "Education Institute",
		"Major", "Graduation Year", "Certification", "Spouse Name", "Children",
		"BPJS Kesehatan", "BPJS Ketenagakerjaan", "Height", "Weight", "Disease History",
		"Last Medical Check", "Bank Account Number", "Bank Name", "Bank Account Name",
		"Tax Status", "Basic Salary", "Allowances", "Total Income",
	}

	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
		})
		f.SetCellStyle(sheet, cell, cell, style)
	}

	// ==============================
	// ⛔ TANPA Repository
	// Gunakan Gorm Full Preload
	// ==============================

	var employees []models.Employee
	err := s.DB.WithContext(ctx).
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("EmployeeShifts.Shift").
		Preload("CompanyProfile").
		Where("company_profile_id = ?", companyProfileID).
		Find(&employees).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}

	// ==============================
	//  Loop isi data baris
	// ==============================
	for i, emp := range employees {
		row := i + 2

		email := "-"
		if emp.User != nil {
			email = emp.User.Email
		}

		deptName, roleName, shiftName := "-", "-", "-"

		if emp.Department != nil {
			deptName = emp.Department.Name
		}

		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		if len(emp.EmployeeShifts) > 0 && emp.EmployeeShifts[0].Shift != nil {
			shiftName = emp.EmployeeShifts[0].Shift.ShiftName
		}

		// ===========================================
		// Format tanggal
		// ===========================================
		birthDate := ""
		if emp.BirthDate != nil {
			birthDate = helpers.DateFormat(*emp.BirthDate)
		}
		joinedDate := ""
		if emp.JoinedDate != nil {
			joinedDate = helpers.DateFormat(*emp.JoinedDate)
		}
		resignDate := ""
		if emp.ResignDate != nil {
			resignDate = helpers.DateFormat(*emp.ResignDate)
		}
		lastMedicalCheck := ""
		if emp.LastMedicalCheck != nil {
			lastMedicalCheck = helpers.DateFormat(*emp.LastMedicalCheck)
		}

		// ==============================
		// Convert JSON StringField
		// ==============================
		certificationStr := "[]"
		childrenStr := "[]"

		if emp.Certification != nil && len(*emp.Certification) > 0 {
			certificationStr = string(*emp.Certification)
		}
		if emp.Children != nil && len(*emp.Children) > 0 {
			childrenStr = string(*emp.Children)
		}

		data := []interface{}{
			email, emp.Picture, emp.FullName, emp.BirthPlace, birthDate, emp.Gender,
			emp.KTPNumber, emp.NPWPNumber, emp.MaritalStatus, emp.Citizenship, emp.Religion,
			emp.Address, emp.DomicileAddress, emp.BloodType, emp.IDCardNumber, emp.EmploymentStatus,
			joinedDate, resignDate, emp.Status, deptName, roleName, shiftName,
			emp.PhoneNumber, emp.EmergencyPhone, emp.LastEducation, emp.EducationInstitute,
			emp.Major, emp.GraduationYear, certificationStr, emp.SpouseName, childrenStr,
			emp.BPJSForHealth, emp.BPJSForWork, emp.Height, emp.Weight, emp.DiseaseHistory,
			lastMedicalCheck, emp.BankAccountNumber, emp.BankName,
			emp.BankAccountName, emp.TaxStatus, emp.BasicSalary, emp.Allowances, emp.TotalIncome,
		}

		for j, val := range data {
			cell, _ := excelize.CoordinatesToCellName(j+1, row)
			f.SetCellValue(sheet, cell, val)
		}
	}

	// Set auto width
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheet, col, col, 20)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write excel: %w", err)
	}

	return buf, nil
}

// func (s *EmployeeManagementService) ExportEmployees(companyProfileID uuid.UUID) (*bytes.Buffer, error) {
// 	f := excelize.NewFile()
// 	sheet := "Employees"
// 	f.SetSheetName("Sheet1", sheet)

// 	headers := []string{
// 		"Email",
// 		"Picture",
// 		"Full Name",
// 		"Birth Place",
// 		"Birth Date",
// 		"Gender",
// 		"KTP Number",
// 		"NPWP Number",
// 		"Marital Status",
// 		"Citizenship",
// 		"Religion",
// 		"Address",
// 		"Domicile Address",
// 		"Blood Type",

// 		"ID Card Number",
// 		"Employment Status",
// 		"Joined Date",
// 		"Resign Date",
// 		"Status",
// 		"Department",
// 		"Role",
// 		"Shift",

// 		"Phone Number",
// 		"Emergency Phone",

// 		"Last Education",
// 		"Education Institute",
// 		"Major",
// 		"Graduation Year",
// 		"Certification",

// 		"Spouse Name",
// 		"Children",

// 		"BPJS Kesehatan",
// 		"BPJS Ketenagakerjaan",
// 		"Height",
// 		"Weight",
// 		"Disease History",
// 		"Last Medical Check",

// 		"Bank Account Number",
// 		"Bank Name",
// 		"Bank Account Name",
// 		"Tax Status",
// 		"Basic Salary",
// 		"Allowances",
// 		"Total Income",
// 	}

// 	for i, h := range headers {
// 		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
// 		f.SetCellValue(sheet, cell, h)
// 		style, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
// 		f.SetCellStyle(sheet, cell, cell, style)
// 	}

// 	var employees []models.Employee
// 	err := s.DB.
// 		Preload("User").
// 		Preload("Department").
// 		Preload("Role").
// 		Preload("EmployeeShifts.Shift", "employee_shifts.is_active = ?", true).
// 		Where("company_profile_id = ?", companyProfileID).
// 		Find(&employees).Error
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to fetch employees: %w", err)
// 	}

// 	for i, emp := range employees {
// 		row := i + 2

// 		email := ""
// 		if emp.User != nil {
// 			email = emp.User.Email
// 		}

// 		deptName, roleName, shiftName := "-", "-", "-"
// 		if emp.Department != nil {
// 			deptName = emp.Department.Name
// 		}
// 		if emp.Role != nil {
// 			roleName = emp.Role.Name
// 		}
// 		if len(emp.EmployeeShifts) > 0 && emp.EmployeeShifts[0].Shift != nil {
// 			shiftName = emp.EmployeeShifts[0].Shift.ShiftName
// 		}

// 		joinedDate := ""
// 		if emp.JoinedDate != nil {
// 			joinedDate = helpers.DateFormat(*emp.JoinedDate)
// 		}
// 		resignDate := ""
// 		if emp.ResignDate != nil {
// 			resignDate = helpers.DateFormat(*emp.ResignDate)
// 		}
// 		birthDate := ""
// 		if emp.BirthDate != nil {
// 			birthDate = helpers.DateFormat(*emp.BirthDate)
// 		}

// 		certificationStr := "-"
// 		if emp.Certification != nil {
// 			certificationStr = string(*emp.Certification)
// 			if certificationStr == "" {
// 				certificationStr = "[]"
// 			}
// 		}

// 		childrenStr := "-"
// 		if emp.Children != nil {
// 			childrenStr = string(*emp.Children)
// 			if childrenStr == "" {
// 				childrenStr = "[]"
// 			}
// 		}

// 		data := []interface{}{
// 			email,
// 			emp.Picture,
// 			emp.FullName,
// 			emp.BirthPlace,
// 			birthDate,
// 			emp.Gender,
// 			emp.KTPNumber,
// 			emp.NPWPNumber,
// 			emp.MaritalStatus,
// 			emp.Citizenship,
// 			emp.Religion,
// 			emp.Address,
// 			emp.DomicileAddress,
// 			emp.BloodType,

// 			emp.IDCardNumber,
// 			emp.EmploymentStatus,
// 			joinedDate,
// 			resignDate,
// 			emp.Status,
// 			deptName,
// 			roleName,
// 			shiftName,

// 			emp.PhoneNumber,
// 			emp.EmergencyPhone,

// 			emp.LastEducation,
// 			emp.EducationInstitute,
// 			emp.Major,
// 			emp.GraduationYear,
// 			certificationStr,

// 			emp.SpouseName,
// 			childrenStr,

// 			emp.BPJSForHealth,
// 			emp.BPJSForWork,
// 			emp.Height,
// 			emp.Weight,
// 			emp.DiseaseHistory,
// 			emp.LastMedicalCheck,

// 			emp.BankAccountNumber,
// 			emp.BankName,
// 			emp.BankAccountName,
// 			emp.TaxStatus,
// 			emp.BasicSalary,
// 			emp.Allowances,
// 			emp.TotalIncome,
// 		}

// 		for j, val := range data {
// 			cell, _ := excelize.CoordinatesToCellName(j+1, row)
// 			f.SetCellValue(sheet, cell, val)
// 		}
// 	}

// 	for i := range headers {
// 		col, _ := excelize.ColumnNumberToName(i + 1)
// 		f.SetColWidth(sheet, col, col, 20)
// 	}

// 	buf := new(bytes.Buffer)
// 	if err := f.Write(buf); err != nil {
// 		return nil, fmt.Errorf("failed to write Excel file: %w", err)
// 	}

// 	return buf, nil
// }

func (s *EmployeeManagementService) SearchEmployees(userID, companyProfileID uuid.UUID, searchQuery string) (*dto.DataEmployee, error) {

	var employees []models.Employee

	query := s.DB.
		Model(&models.Employee{}).
		Joins("LEFT JOIN users ON users.id = employees.user_id").
		Joins("LEFT JOIN departments ON departments.id = employees.department_id").
		Joins("LEFT JOIN roles ON roles.id = employees.role_id").
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("EmployeeShifts.Shift").
		Where("employees.company_profile_id = ?", companyProfileID)

	if strings.TrimSpace(searchQuery) != "" {
		p := "%" + strings.ToLower(strings.TrimSpace(searchQuery)) + "%"

		query = query.Where(`
            LOWER(employees.full_name) LIKE ? OR
            LOWER(users.email) LIKE ? OR
            LOWER(departments.name) LIKE ? OR
            LOWER(roles.name) LIKE ? OR
            LOWER(employees.status) LIKE ? OR
            LOWER(employees.employment_status) LIKE ? OR
            LOWER(COALESCE(employees.phone_number, '')) LIKE ?
        `, p, p, p, p, p, p, p)
	}

	if err := query.Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to search employees: %w", err)
	}

	var payloads []dto.EmployeePayload

	for _, emp := range employees {

		// ===== USER =====
		email := ""
		isVerified := false
		if emp.User != nil {
			email = emp.User.Email
			isVerified = emp.User.IsVerified
		}

		// ===== DEPARTMENT =====
		deptName := ""
		if emp.Department != nil {
			deptName = emp.Department.Name
		}

		// ===== ROLE =====
		roleName := ""
		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		// ===== JOINED DATE =====
		joinedDate := ""
		if emp.JoinedDate != nil {
			joinedDate = emp.JoinedDate.Format("2006-01-02")
		}

		// ===== PHONE =====
		phone := helpers.DerefString(emp.PhoneNumber)

		// ===== PICTURE =====
		picture := helpers.DerefString(emp.Picture)

		// ===== SHIFT =====
		var shiftDTO *dto.ShiftInfo

		if len(emp.EmployeeShifts) > 0 {
			var chosen *models.EmployeeShift

			for i := range emp.EmployeeShifts {
				if emp.EmployeeShifts[i].IsActive && emp.EmployeeShifts[i].Shift != nil {
					chosen = &emp.EmployeeShifts[i]
					break
				}
			}

			if chosen == nil {
				for i := range emp.EmployeeShifts {
					if emp.EmployeeShifts[i].Shift != nil {
						chosen = &emp.EmployeeShifts[i]
						break
					}
				}
			}

			if chosen != nil && chosen.Shift != nil {

				// Decode DayOfWeek JSON
				var dayOfWeek []int
				if chosen.Shift.DayOfWeek != nil {
					_ = json.Unmarshal(chosen.Shift.DayOfWeek, &dayOfWeek)
				}

				shiftDTO = &dto.ShiftInfo{
					ID:        chosen.Shift.ID.String(),
					ShiftName: chosen.Shift.ShiftName,
					ShiftTime: fmt.Sprintf("%s - %s", chosen.Shift.StartTime, chosen.Shift.EndTime),
					DayOfWeek: dayOfWeek,
				}
			}
		}

		payloads = append(payloads, dto.EmployeePayload{
			ID:               emp.ID.String(),
			CompanyName:      emp.CompanyProfile.Name,
			Email:            email,
			IsVerified:       isVerified,
			IDCardNumber:     helpers.DerefString(emp.IDCardNumber),
			FullName:         emp.FullName,
			DepartmentName:   deptName,
			RoleName:         roleName,
			EmploymentStatus: emp.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           emp.Status,
			PhoneNumber:      phone,
			Picture:          picture,
			Shifts:           shiftDTO,
		})
	}

	return &dto.DataEmployee{
		Count: len(payloads),
		Data:  payloads,
	}, nil
}
