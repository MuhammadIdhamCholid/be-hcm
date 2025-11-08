package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gorm.io/gorm"
)

type EmployeeManagementServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	CreateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeCreateRequest, ipAddress string) (*dto.EmployeePayload, error)
	UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeUpdateRequest, ipAddress string) (*dto.EmployeePayload, error)
	DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error

	DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error)
	DetailEmployee(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.EmployeePayload, error)

	AssignShiftToEmployees(userID, employeeID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) ([]*dto.EmployeePayload, error)
	GenerateEmployeeTemplate(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error)
	ImportEmployees(userID, employeeID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error)
	ExportEmployees(companyProfileID uuid.UUID) (*bytes.Buffer, error)
	SearchEmployees(userID, employeeID, companyProfileID uuid.UUID, searchQuery string) (*dto.DataEmployee, error)
}

type EmployeeManagementService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewEmployeeManagementService(db *gorm.DB, enforcer *casbin.Enforcer) EmployeeManagementServiceInterface {
	return &EmployeeManagementService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *EmployeeManagementService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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

func toTitleCase(s string) string {
	return cases.Title(language.Indonesian).String(strings.ToLower(strings.TrimSpace(s)))
}

func safeFormatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("31 January 2006")
}

func (s *EmployeeManagementService) CreateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeCreateRequest, ipAddress string) (*dto.EmployeePayload, error) {
	var (
		user          models.User
		role          models.Role
		department    models.Department
		employee      models.Employee
		ticket        models.LeaveTicket
		emailToSend   string
		emailBody     string
		needSendEmail bool
	)

	req.FullName = toTitleCase(req.FullName)
	req.Department = toTitleCase(req.Department)
	req.Role = toTitleCase(req.Role)
	req.EmploymentStatus = toTitleCase(req.EmploymentStatus)

	if strings.TrimSpace(req.FullName) == "" {
		return nil, fmt.Errorf("full name is required")
	}
	if strings.TrimSpace(req.Email) == "" {
		return nil, fmt.Errorf("email is required")
	}
	if strings.TrimSpace(req.Department) == "" {
		return nil, fmt.Errorf("department is required")
	}
	if strings.TrimSpace(req.Role) == "" {
		return nil, fmt.Errorf("role is required")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("LOWER(name) = LOWER(?) AND company_profile_id = ?", req.Role, companyProfileID).
			First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("role '%s' not found", req.Role)
			}
			return fmt.Errorf("failed to query role: %w", err)
		}

		if err := tx.Where("LOWER(name) = LOWER(?) AND company_profile_id = ?", req.Department, companyProfileID).
			First(&department).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("department '%s' not found", req.Department)
			}
			return fmt.Errorf("failed to query department: %w", err)
		}

		if err := tx.Where("email = ?", req.Email).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				defaultPassword := "passwordhcmosi"

				attrs := map[string]interface{}{
					"role":    role.Name,
					"role_id": role.ID.String(),
				}
				attrsJSON, _ := json.Marshal(attrs)

				user = models.User{
					ID:               uuid.New(),
					Email:            req.Email,
					Password:         defaultPassword,
					PasswordDefault:  defaultPassword,
					IsVerified:       true,
					NeedsProfile:     false,
					Attributes:       attrsJSON,
					CompanyProfileID: &companyProfileID,
					CreatedAt:        time.Now(),
					UpdatedAt:        time.Now(),
				}

				if err := tx.Create(&user).Error; err != nil {
					return fmt.Errorf("failed to create user: %w", err)
				}

				emailToSend = req.Email
				emailBody = utils.GenerateEmployeeEmail(req.FullName, req.Email, defaultPassword)
				needSendEmail = true
			} else {
				return fmt.Errorf("failed to query user: %w", err)
			}
		} else {
			return fmt.Errorf("user with email %s already exists", req.Email)
		}

		var joinedDate *time.Time
		if req.JoinedDate != "" {
			if parsed, err := time.Parse("2006-01-02", req.JoinedDate); err == nil {
				joinedDate = &parsed
			}
		}

		employee = models.Employee{
			ID:               uuid.New(),
			UserID:           user.ID,
			CompanyProfileID: companyProfileID,
			IDCardNumber:     req.IDCardNumber,
			FullName:         req.FullName,
			DepartmentID:     &department.ID,
			RoleID:           role.ID,
			EmploymentStatus: req.EmploymentStatus,
			JoinedDate:       joinedDate,
			Status:           "active",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		if err := tx.Create(&employee).Error; err != nil {
			return fmt.Errorf("failed to create employee: %w", err)
		}

		leaveTypes := []string{"annual", "sick", "give-birth", "grief", "marriage"}
		for _, leaveType := range leaveTypes {
			ticket = models.LeaveTicket{
				ID:               uuid.New(),
				CompanyProfileID: companyProfileID,
				EmployeeID:       employee.ID,
				LeaveType:        leaveType,
				Year:             time.Now().Year(),
				MaxQuantity:      5,
				Used:             0,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}
			if err := tx.Create(&ticket).Error; err != nil {
				return fmt.Errorf("failed to create default leave ticket (%s): %w", leaveType, err)
			}
		}

		action := fmt.Sprintf("Created new employee '%s'", req.FullName)
		if err := s.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	go func() {
		domain := "company:" + companyProfileID.String()
		userKey := "user:" + user.ID.String()
		roleKey := "role:" + role.Name + "_" + companyProfileID.String()
		_, _ = s.Enforcer.AddGroupingPolicy(userKey, roleKey, domain)
		_ = s.Enforcer.SavePolicy()
	}()

	if needSendEmail {
		go func() {
			if err := utils.SendEmail(emailToSend, "Akun Anda berhasil dibuat", emailBody); err != nil {
				log.Printf("[WARN] Failed to send email to %s: %v", emailToSend, err)
			}
		}()
	}

	resp := &dto.EmployeePayload{
		ID:               employee.ID.String(),
		UserID:           user.ID.String(),
		CompanyProfileID: companyProfileID.String(),
		Email:            user.Email,
		PasswordDefault:  user.PasswordDefault,
		IsVerified:       user.IsVerified,
		IDCardNumber:     safeString(req.IDCardNumber),
		FullName:         employee.FullName,
		DepartmentID:     department.ID.String(),
		DepartmentName:   department.Name,
		RoleID:           role.ID.String(),
		RoleName:         role.Name,
		EmploymentStatus: employee.EmploymentStatus,
		JoinedDate:       safeFormatDate(employee.JoinedDate),
		Status:           employee.Status,
	}

	return resp, nil
}

func (s *EmployeeManagementService) UpdateEmployee(userID, employeeID, companyProfileID uuid.UUID, req dto.EmployeeUpdateRequest, ipAddress string) (*dto.EmployeePayload, error) {

	var (
		role            models.Role
		department      models.Department
		sendActivation  bool
		activationEmail string
		activationBody  string
	)

	req.FullName = toTitleCase(req.FullName)
	req.Department = toTitleCase(req.Department)
	req.Role = toTitleCase(req.Role)
	req.EmploymentStatus = toTitleCase(req.EmploymentStatus)
	req.Status = toTitleCase(req.Status)

	var resp dto.EmployeePayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.Preload("User").
			Preload("Department").
			Preload("Role").
			Preload("EmployeeShifts.Shift").
			Where("id = ? AND company_profile_id = ?", employeeID, companyProfileID).
			First(&employee).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("employee not found")
			}
			return fmt.Errorf("failed to fetch employee: %w", err)
		}

		if req.Email != "" && req.Email != employee.User.Email {
			var existing models.User
			if err := tx.Where("email = ? AND id <> ?", req.Email, employee.User.ID).
				First(&existing).Error; err == nil {
				return fmt.Errorf("email %s already in use", req.Email)
			}
			employee.User.Email = req.Email
			if err := tx.Save(&employee.User).Error; err != nil {
				return fmt.Errorf("failed to update user email: %w", err)
			}
		}

		if req.Password != "" {
			hashed, err := utils.HashPassword(req.Password)
			if err != nil {
				return fmt.Errorf("failed to hash password: %w", err)
			}
			employee.User.Password = hashed
			employee.User.PasswordDefault = ""
			if err := tx.Save(&employee.User).Error; err != nil {
				return fmt.Errorf("failed to update password: %w", err)
			}
		}

		if req.Department != "" {
			if err := tx.Where("LOWER(name) = LOWER(?) AND company_profile_id = ?", req.Department, companyProfileID).
				First(&department).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("department '%s' not found", req.Department)
				}
				return fmt.Errorf("failed to query department: %w", err)
			}
			employee.DepartmentID = &department.ID
		} else if employee.Department != nil {
			department = *employee.Department
		}

		if req.Role != "" {
			if err := tx.Where("LOWER(name) = LOWER(?) AND company_profile_id = ?", req.Role, companyProfileID).
				First(&role).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("role '%s' not found", req.Role)
				}
				return fmt.Errorf("failed to query role: %w", err)
			}
			employee.RoleID = role.ID
		} else if employee.Role != nil {
			role = *employee.Role
		}

		if req.IDCardNumber != "" {
			employee.IDCardNumber = &req.IDCardNumber
		}
		if req.FullName != "" {
			employee.FullName = req.FullName
		}
		if req.EmploymentStatus != "" {
			employee.EmploymentStatus = req.EmploymentStatus
		}
		if req.Status != "" {
			employee.Status = req.Status
		}

		if req.PKWTTNumber != nil {
			newValue := strings.TrimSpace(*req.PKWTTNumber)
			if newValue == "" {
				employee.PKWTTNumber = nil
			} else {
				var existing models.Employee
				if err := tx.
					Where("company_profile_id = ? AND pkwtt_number = ? AND id <> ?", companyProfileID, newValue, employee.ID).
					First(&existing).Error; err == nil {
					return fmt.Errorf("PKWTT number '%s' already exists for this company", newValue)
				}
				employee.PKWTTNumber = &newValue
			}
		}

		if req.JoinedDate != nil && *req.JoinedDate != "" {
			parsedDate, err := time.Parse("2006-01-02", *req.JoinedDate)
			if err != nil {
				return fmt.Errorf("invalid joinedDate format, must be 2006-01-02")
			}
			employee.JoinedDate = &parsedDate
		}

		wasUnverified := !employee.User.IsVerified
		if req.IsVerified != nil && *req.IsVerified && wasUnverified {
			employee.User.IsVerified = true
			if err := tx.Save(&employee.User).Error; err != nil {
				return fmt.Errorf("failed to update verification status: %w", err)
			}

			activationEmail = employee.User.Email
			activationBody = fmt.Sprintf(
				"Halo %s,\n\nAkun Anda telah diaktifkan! Silakan login menggunakan:\nEmail: %s\nPassword: (gunakan password default atau yang telah Anda ubah)\n\nSalam,\nTim HRD",
				employee.FullName,
				employee.User.Email,
			)
			sendActivation = true
		}

		employee.UpdatedAt = time.Now()
		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		action := fmt.Sprintf("Updated employee '%s'", employee.FullName)
		if err := s.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = dto.EmployeePayload{
				ID:               employee.ID.String(),
				UserID:           employee.User.ID.String(),
				CompanyProfileID: companyProfileID.String(),
				Email:            employee.User.Email,
				IsVerified:       employee.User.IsVerified,
				IDCardNumber:     safeString(employee.IDCardNumber),
				FullName:         employee.FullName,
				DepartmentID:     employee.DepartmentID.String(),
				DepartmentName:   department.Name,
				RoleID:           employee.RoleID.String(),
				RoleName:         role.Name,
				EmploymentStatus: employee.EmploymentStatus,
				PKWTTNumber:      safeString(employee.PKWTTNumber),
				JoinedDate:       safeFormatDate(employee.JoinedDate),
				Status:           employee.Status,
				Shifts: func() *dto.ShiftDataPayload {
					if len(employee.EmployeeShifts) > 0 {
						active := employee.EmployeeShifts[0]
						return &dto.ShiftDataPayload{
							ID:        active.Shift.ID.String(),
							Name:      active.Shift.ShiftName,
							StartTime: active.Shift.StartTime,
							EndTime:   active.Shift.EndTime,
						}
					}
					return nil
				}(),
			}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if sendActivation {
		go func() {
			if err := utils.SendEmail(activationEmail, "Akun Anda Telah Aktif", activationBody); err != nil {
				log.Printf("[WARN] Failed to send activation email to %s: %v", activationEmail, err)
			}
		}()
	}

	if req.Role != "" {
		go func() {
			domain := "company:" + companyProfileID.String()
			userKey := "user:" + employeeID.String()
			roleKey := "role:" + role.Name + "_" + companyProfileID.String()
			_, _ = s.Enforcer.AddGroupingPolicy(userKey, roleKey, domain)
			_ = s.Enforcer.SavePolicy()
		}()
	}

	return &resp, nil
}

func (s *EmployeeManagementService) DeleteEmployee(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee
		if err := tx.Preload("User").
			Preload("Department").
			Preload("Role").
			Where("id = ? AND company_profile_id = ?", employeeID, companyProfileID).
			First(&employee).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("employee not found")
			}
			return fmt.Errorf("failed to fetch employee: %w", err)
		}

		if err := tx.Where("employee_id = ? AND company_profile_id = ?", employee.ID, companyProfileID).
			Delete(&models.EmployeeShift{}).Error; err != nil {
			log.Printf("[WARN] failed to delete employee shifts: %v", err)
		}

		if err := tx.Where("employee_id = ?", employee.ID).
			Delete(&models.LeaveTicket{}).Error; err != nil {
			log.Printf("[WARN] failed to delete leave tickets: %v", err)
		}

		if err := tx.Delete(&employee).Error; err != nil {
			return fmt.Errorf("failed to delete employee: %w", err)
		}

		if employee.User != nil {
			var count int64
			if err := tx.Model(&models.Employee{}).
				Where("user_id = ? AND company_profile_id = ?", employee.User.ID, companyProfileID).
				Count(&count).Error; err != nil {
				log.Printf("[WARN] failed to count other employees for user: %v", err)
			}

			if count == 0 {
				if err := tx.Delete(&employee.User).Error; err != nil {
					log.Printf("[WARN] failed to delete user (id=%s): %v", employee.User.ID, err)
				}
			}
		}

		action := fmt.Sprintf("Deleted employee '%s'", employee.FullName)
		if err := s.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
			log.Printf("[WARN] failed to log delete action: %v", err)
		}

		return nil
	})
}

func (s *EmployeeManagementService) DataEmployee(ctx context.Context, userID, companyProfileID uuid.UUID) (*dto.DataEmployee, error) {
	var employees []models.Employee

	if err := s.DB.
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("EmployeeShifts", "is_active = ?", true).
		Preload("EmployeeShifts.Shift").
		Where("company_profile_id = ?", companyProfileID).
		Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}

	var responses []dto.EmployeePayload

	for _, emp := range employees {
		var shiftData *dto.ShiftDataPayload
		for _, empShift := range emp.EmployeeShifts {
			if empShift.IsActive && empShift.Shift != nil {
				shift := empShift.Shift
				shiftData = &dto.ShiftDataPayload{
					ID:        shift.ID.String(),
					Name:      shift.ShiftName,
					StartTime: shift.StartTime,
					EndTime:   shift.EndTime,
				}
				break
			}
		}

		var deptID, deptName, roleID, roleName string
		if emp.DepartmentID != nil {
			deptID = emp.DepartmentID.String()
		}
		if emp.Department != nil {
			deptName = emp.Department.Name
		}
		if emp.RoleID != uuid.Nil {
			roleID = emp.RoleID.String()
		}
		if emp.Role != nil {
			roleName = emp.Role.Name
		}

		var idCard, pkwtt, phone, picture string
		if emp.IDCardNumber != nil {
			idCard = *emp.IDCardNumber
		}
		if emp.PKWTTNumber != nil {
			pkwtt = *emp.PKWTTNumber
		}
		if emp.PhoneNumber != nil {
			phone = *emp.PhoneNumber
		}
		if emp.Picture != nil {
			picture = *emp.Picture
		}

		joinedDate := ""
		if emp.JoinedDate != nil && !emp.JoinedDate.IsZero() {
			joinedDate = emp.JoinedDate.Format("31 January 2006")
		}

		payload := dto.EmployeePayload{
			ID:               emp.ID.String(),
			UserID:           emp.UserID.String(),
			CompanyProfileID: companyProfileID.String(),
			Email:            emp.User.Email,
			IsVerified:       emp.User.IsVerified,
			IDCardNumber:     idCard,
			FullName:         emp.FullName,
			DepartmentID:     deptID,
			DepartmentName:   deptName,
			RoleID:           roleID,
			RoleName:         roleName,
			EmploymentStatus: emp.EmploymentStatus,
			PKWTTNumber:      pkwtt,
			JoinedDate:       joinedDate,
			Status:           emp.Status,
			PhoneNumber:      phone,
			Picture:          picture,
			Shifts:           shiftData,
		}

		responses = append(responses, payload)
	}

	result := &dto.DataEmployee{
		Count: len(responses),
		Data:  responses,
	}

	return result, nil
}

func (s *EmployeeManagementService) DetailEmployee(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.EmployeePayload, error) {
	var emp models.Employee

	err := s.DB.
		Preload("User").
		Preload("Department").
		Preload("Role").
		Preload("EmployeeShifts", "is_active = ?", true).
		Preload("EmployeeShifts.Shift").
		Where("id = ? AND company_profile_id = ?", employeeID, companyProfileID).
		First(&emp).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("employee not found")
		}
		return nil, fmt.Errorf("failed to get employee detail: %w", err)
	}

	var shiftData *dto.ShiftDataPayload
	for _, empShift := range emp.EmployeeShifts {
		if empShift.IsActive && empShift.Shift != nil {
			shift := empShift.Shift
			shiftData = &dto.ShiftDataPayload{
				ID:        shift.ID.String(),
				Name:      shift.ShiftName,
				StartTime: shift.StartTime,
				EndTime:   shift.EndTime,
			}
			break
		}
	}

	var deptID, deptName, roleID, roleName string
	if emp.DepartmentID != nil {
		deptID = emp.DepartmentID.String()
	}
	if emp.Department != nil {
		deptName = emp.Department.Name
	}
	if emp.RoleID != uuid.Nil {
		roleID = emp.RoleID.String()
	}
	if emp.Role != nil {
		roleName = emp.Role.Name
	}

	var idCard, pkwtt, phone, picture string
	if emp.IDCardNumber != nil {
		idCard = *emp.IDCardNumber
	}
	if emp.PKWTTNumber != nil {
		pkwtt = *emp.PKWTTNumber
	}
	if emp.PhoneNumber != nil {
		phone = *emp.PhoneNumber
	}
	if emp.Picture != nil {
		picture = *emp.Picture
	}

	joinedDate := ""
	if emp.JoinedDate != nil && !emp.JoinedDate.IsZero() {
		joinedDate = emp.JoinedDate.Format("02/01/2006")
	}

	resp := dto.EmployeePayload{
		ID:               emp.ID.String(),
		UserID:           emp.UserID.String(),
		CompanyProfileID: companyProfileID.String(),
		Email:            emp.User.Email,
		IsVerified:       emp.User.IsVerified,
		IDCardNumber:     idCard,
		FullName:         emp.FullName,
		DepartmentID:     deptID,
		DepartmentName:   deptName,
		RoleID:           roleID,
		RoleName:         roleName,
		EmploymentStatus: emp.EmploymentStatus,
		PKWTTNumber:      pkwtt,
		JoinedDate:       joinedDate,
		Status:           emp.Status,
		PhoneNumber:      phone,
		Picture:          picture,
		Shifts:           shiftData,
	}

	return &resp, nil
}

func (s *EmployeeManagementService) AssignShiftToEmployees(userID, employeeID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) ([]*dto.EmployeePayload, error) {

	var responses []*dto.EmployeePayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var shift models.Shift
		if err := tx.
			Where("id = ? AND company_profile_id = ?", req.ShiftID, companyProfileID).
			First(&shift).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return fmt.Errorf("failed to get shift: %w", err)
		}

		var employees []models.Employee
		if err := tx.
			Preload("User").
			Preload("Department").
			Preload("Role").
			Where("id IN ? AND company_profile_id = ?", req.EmployeeIDs, companyProfileID).
			Find(&employees).Error; err != nil {
			return fmt.Errorf("failed to get employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found for the given IDs")
		}

		now := time.Now()

		for _, emp := range employees {

			if emp.DepartmentID == nil {
				return fmt.Errorf("employee '%s' does not have a department assigned", emp.FullName)
			}

			if err := tx.Model(&models.EmployeeShift{}).
				Where("employee_id = ? AND company_profile_id = ? AND is_active = ?", emp.ID, companyProfileID, true).
				Update("is_active", false).Error; err != nil {
				return fmt.Errorf("failed to deactivate old shift for employee %s: %w", emp.FullName, err)
			}

			newShift := models.EmployeeShift{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          shift.ID,
				CompanyProfileID: companyProfileID,
				CreatedAt:        now,
				UpdatedAt:        now,
			}
			if err := tx.Create(&newShift).Error; err != nil {
				return fmt.Errorf("failed to assign new shift for employee %s: %w", emp.FullName, err)
			}

			payload := dto.EmployeePayload{
				ID:               emp.ID.String(),
				UserID:           emp.UserID.String(),
				CompanyProfileID: companyProfileID.String(),
				Email: func() string {
					if emp.User != nil {
						return emp.User.Email
					}
					return ""
				}(),
				IsVerified:   emp.User != nil && emp.User.IsVerified,
				IDCardNumber: *emp.IDCardNumber,
				FullName:     emp.FullName,
				DepartmentID: func() string {
					if emp.DepartmentID != nil {
						return emp.DepartmentID.String()
					} else {
						return ""
					}
				}(),
				DepartmentName: func() string {
					if emp.Department != nil {
						return emp.Department.Name
					} else {
						return ""
					}
				}(),
				RoleID: func() string {
					if emp.RoleID != uuid.Nil {
						return emp.RoleID.String()
					} else {
						return ""
					}
				}(),
				RoleName: func() string {
					if emp.Role != nil {
						return emp.Role.Name
					} else {
						return ""
					}
				}(),
				EmploymentStatus: emp.EmploymentStatus,
				PKWTTNumber: func() string {
					if emp.PKWTTNumber != nil {
						return *emp.PKWTTNumber
					}
					return ""
				}(),
				JoinedDate: func() string {
					if !emp.JoinedDate.IsZero() {
						return emp.JoinedDate.Format("31 January 2006")
					}
					return ""
				}(),
				Status: emp.Status,
				Shifts: &dto.ShiftDataPayload{
					ID:        shift.ID.String(),
					Name:      shift.ShiftName,
					StartTime: shift.StartTime,
					EndTime:   shift.EndTime,
				},
			}

			responses = append(responses, &payload)
		}

		action := fmt.Sprintf("Assigned shift '%s' to %d employees", shift.ShiftName, len(employees))
		if err := s.LogAction(tx, userID, companyProfileID, action, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return responses, nil
}

func (s *EmployeeManagementService) GenerateEmployeeTemplate(userID, employeeID, companyProfileID uuid.UUID, ipAddress string) (*bytes.Buffer, error) {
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

		if err := tx.First(&employee, "id = ? AND company_profile_id = ?", employeeID, companyProfileID).Error; err != nil {
			employee.FullName = "Unknown"
		}

		if err := s.LogAction(tx, userID, companyProfileID, "Downloaded employee template", ipAddress); err != nil {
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

func (s *EmployeeManagementService) ImportEmployees(userID, employeeID, companyProfileID uuid.UUID, ipAddress string, file multipart.File) ([]dto.EmployeePayload, error) {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read Excel file: %w", err)
	}
	defer f.Close()

	sheet := "EmployeeTemplate"
	if !s.sheetExists(f, sheet) {
		sheetList := f.GetSheetList()
		if len(sheetList) == 0 {
			return nil, fmt.Errorf("no sheets found in Excel file")
		}
		sheet = sheetList[0]
		log.Printf("[INFO] Using sheet: %s", sheet)
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("failed to read rows from sheet: %w", err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("no data found in Excel file")
	}

	var (
		successList []dto.EmployeePayload
		failedRows  []string
	)

	var departments []models.Department
	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&departments).Error; err != nil {
		return nil, fmt.Errorf("failed to load departments: %w", err)
	}
	var roles []models.Role
	if err := s.DB.Where("company_profile_id = ?", companyProfileID).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to load roles: %w", err)
	}

	validDept := make(map[string]bool)
	for _, d := range departments {
		validDept[strings.ToLower(strings.TrimSpace(d.Name))] = true
	}
	validRole := make(map[string]bool)
	for _, r := range roles {
		validRole[strings.ToLower(strings.TrimSpace(r.Name))] = true
	}

	for i, row := range rows[1:] {
		if len(row) < 7 {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: incomplete data", i+2))
			continue
		}

		email := strings.TrimSpace(row[0])
		idCard := strings.TrimSpace(row[1])
		fullName := strings.TrimSpace(row[2])
		deptName := strings.TrimSpace(row[3])
		roleName := strings.TrimSpace(row[4])
		employmentStatus := strings.TrimSpace(row[5])
		rawDate := strings.TrimSpace(row[6])

		if email == "" || fullName == "" {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: email or full name empty", i+2))
			continue
		}

		if !validDept[strings.ToLower(deptName)] {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: unknown department '%s'", i+2, deptName))
			continue
		}
		if !validRole[strings.ToLower(roleName)] {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: unknown role '%s'", i+2, roleName))
			continue
		}

		joinedDate := ""
		if rawDate != "" {
			if parsed, err := parseExcelDate(rawDate); err == nil {
				joinedDate = parsed
			} else {
				failedRows = append(failedRows, fmt.Sprintf("Row %d: invalid date '%s'", i+2, rawDate))
				continue
			}
		}

		req := dto.EmployeeCreateRequest{
			Email:            email,
			IDCardNumber:     &idCard,
			FullName:         fullName,
			Department:       deptName,
			Role:             roleName,
			EmploymentStatus: employmentStatus,
			JoinedDate:       joinedDate,
		}

		resp, err := s.CreateEmployee(userID, employeeID, companyProfileID, req, ipAddress)
		if err != nil {
			failedRows = append(failedRows, fmt.Sprintf("Row %d failed: %v", i+2, err))
			continue
		}

		if resp != nil {
			successList = append(successList, *resp)
			log.Printf("[INFO] Row %d imported successfully: %s", i+2, email)
		} else {
			failedRows = append(failedRows, fmt.Sprintf("Row %d: returned nil response", i+2))
		}
	}

	if err := s.DB.Transaction(func(tx *gorm.DB) error {
		action := fmt.Sprintf("Imported %d employees (failed %d)", len(successList), len(failedRows))
		return s.LogAction(tx, userID, companyProfileID, action, ipAddress)
	}); err != nil {
		log.Printf("[WARN] Failed to log import action: %v", err)
	}

	if len(failedRows) > 0 {
		log.Printf("[WARN] Some rows failed to import:\n%s", strings.Join(failedRows, "\n"))
	}

	return successList, nil
}

func (s *EmployeeManagementService) sheetExists(f *excelize.File, name string) bool {
	for _, n := range f.GetSheetList() {
		if n == name {
			return true
		}
	}
	return false
}

func parseExcelDate(dateStr string) (string, error) {
	if strings.TrimSpace(dateStr) == "" {
		return "", nil
	}

	if serial, err := strconv.ParseFloat(dateStr, 64); err == nil {
		t, err := excelize.ExcelDateToTime(serial, false)
		if err == nil {
			return t.Format("02/01/2006"), nil
		}
	}

	layouts := []string{
		"02/01/2006", // dd/mm/yyyy
		"01/02/2006", // mm/dd/yyyy
		"2006-01-02", // yyyy-mm-dd
		"01-02-2006", // mm-dd-yyyy
		"02-01-2006", // dd-mm-yyyy
		"01-02-06",   // mm-dd-yy
		"02-01-06",   // dd-mm-yy
		"01/02/06",   // mm/dd/yy
		"02/01/06",   // dd/mm/yy
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t.Format("02/01/2006"), nil
		}
	}

	return "", fmt.Errorf("invalid date format: %s", dateStr)
}

func (s *EmployeeManagementService) ExportEmployees(companyProfileID uuid.UUID) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Employees"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"ID Card Number", "Email", "Full Name", "Birth Place", "Birth Date", "Gender",
		"KTP Number", "NPWP Number", "Marital Status", "BPJS Kesehatan", "BPJS Ketenagakerjaan",
		"Address", "Phone Number", "Domicile Address", "Emergency Phone", "Last Education",
		"Employment Status", "Joined Date", "Resign Date", "Status", "Department", "Role",
		"PKWTT Number", "Blood Type", "Health Status", "Medical Record", "Bank Account Number", "Total Income",
	}

	// Set header
	for i, h := range headers {
		cell := fmt.Sprintf("%s1", string(rune('A'+i)))
		f.SetCellValue(sheet, cell, h)
		style, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
		f.SetCellStyle(sheet, cell, cell, style)
	}

	var employees []models.Employee
	err := s.DB.
		Preload("User").
		Preload("Department").
		Preload("Role").
		Where("company_profile_id = ?", companyProfileID).
		Find(&employees).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}

	for i, emp := range employees {
		row := i + 2
		joinedDate, resignDate, birthDate := "", "", ""
		if emp.JoinedDate != nil {
			joinedDate = emp.JoinedDate.Format("02/01/2006")
		}
		if emp.ResignDate != nil {
			resignDate = emp.ResignDate.Format("02/01/2006")
		}
		if emp.BirthDate != nil {
			birthDate = emp.BirthDate.Format("02/01/2006")
		}

		email := ""
		if emp.User != nil {
			email = emp.User.Email
		}

		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), emp.IDCardNumber)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), email)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), emp.FullName)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), emp.BirthPlace)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), birthDate)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), emp.Gender)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), emp.KTPNumber)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), emp.NPWPNumber)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), emp.MaritalStatus)
		f.SetCellValue(sheet, fmt.Sprintf("J%d", row), emp.BPJSForHealth)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", row), emp.BPJSForWork)
		f.SetCellValue(sheet, fmt.Sprintf("L%d", row), emp.Address)
		f.SetCellValue(sheet, fmt.Sprintf("M%d", row), emp.PhoneNumber)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", row), emp.DomicileAddress)
		f.SetCellValue(sheet, fmt.Sprintf("O%d", row), emp.EmergencyPhone)
		f.SetCellValue(sheet, fmt.Sprintf("P%d", row), emp.LastEducation)
		f.SetCellValue(sheet, fmt.Sprintf("Q%d", row), emp.EmploymentStatus)
		f.SetCellValue(sheet, fmt.Sprintf("R%d", row), joinedDate)
		f.SetCellValue(sheet, fmt.Sprintf("S%d", row), resignDate)
		f.SetCellValue(sheet, fmt.Sprintf("T%d", row), emp.Status)
		if emp.Department != nil {
			f.SetCellValue(sheet, fmt.Sprintf("U%d", row), emp.Department.Name)
		}
		if emp.Role != nil {
			f.SetCellValue(sheet, fmt.Sprintf("V%d", row), emp.Role.Name)
		}
		f.SetCellValue(sheet, fmt.Sprintf("W%d", row), emp.PKWTTNumber)
		f.SetCellValue(sheet, fmt.Sprintf("X%d", row), emp.BloodType)
		f.SetCellValue(sheet, fmt.Sprintf("Y%d", row), emp.HealthStatus)
		f.SetCellValue(sheet, fmt.Sprintf("Z%d", row), emp.MedicalRecord)
		f.SetCellValue(sheet, fmt.Sprintf("AA%d", row), emp.BankAccountNumber)
		f.SetCellValue(sheet, fmt.Sprintf("AB%d", row), emp.TotalIncome)
	}

	for i := range headers {
		col := string(rune('A' + i))
		f.SetColWidth(sheet, col, col, 25)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write Excel file: %w", err)
	}

	return buf, nil
}

func (s *EmployeeManagementService) SearchEmployees(userID, employeeID, companyProfileID uuid.UUID, searchQuery string) (*dto.DataEmployee, error) {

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
			LOWER(employees.phone_number::text) LIKE ? OR
			LOWER(employees.pkwtt_number::text) LIKE ?`,
			p, p, p, p, p, p, p, p,
		)
	}

	if err := query.Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to search employees: %w", err)
	}

	var payloads []dto.EmployeePayload
	for _, emp := range employees {
		email := ""
		isVerified := false
		if emp.User != nil {
			email = emp.User.Email
			isVerified = emp.User.IsVerified
		}

		deptID, deptName := "", ""
		if emp.Department != nil {
			deptID = emp.Department.ID.String()
			deptName = emp.Department.Name
		} else if emp.DepartmentID != nil {
			deptID = emp.DepartmentID.String()
		}

		roleID, roleName := "", ""
		if emp.Role != nil {
			roleID = emp.Role.ID.String()
			roleName = emp.Role.Name
		} else if emp.RoleID != uuid.Nil {
			roleID = emp.RoleID.String()
		}

		pkwtt := ""
		if emp.PKWTTNumber != nil {
			pkwtt = *emp.PKWTTNumber
		}

		joinedDate := ""
		if emp.JoinedDate != nil {
			joinedDate = emp.JoinedDate.Format("02/01/2006")
		}

		phone := ""
		if emp.PhoneNumber != nil {
			phone = *emp.PhoneNumber
		}

		picture := ""
		if emp.Picture != nil {
			picture = *emp.Picture
		}

		var shiftDTO *dto.ShiftDataPayload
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
				shiftDTO = &dto.ShiftDataPayload{
					ID:        chosen.Shift.ID.String(),
					Name:      chosen.Shift.ShiftName,
					StartTime: chosen.Shift.StartTime,
					EndTime:   chosen.Shift.EndTime,
				}
			}
		}

		payload := dto.EmployeePayload{
			ID:               emp.ID.String(),
			UserID:           emp.UserID.String(),
			CompanyProfileID: companyProfileID.String(),
			Email:            email,
			IsVerified:       isVerified,
			IDCardNumber:     derefString(emp.IDCardNumber),
			FullName:         emp.FullName,
			DepartmentID:     deptID,
			DepartmentName:   deptName,
			RoleID:           roleID,
			RoleName:         roleName,
			EmploymentStatus: emp.EmploymentStatus,
			PKWTTNumber:      pkwtt,
			JoinedDate:       joinedDate,
			Status:           emp.Status,
			PhoneNumber:      phone,
			Picture:          picture,
			Shifts:           shiftDTO,
		}

		payloads = append(payloads, payload)
	}

	return &dto.DataEmployee{
		Count: len(payloads),
		Data:  payloads,
	}, nil
}

func derefString(ptr *string) string {
	if ptr != nil {
		return *ptr
	}
	return ""
}
