package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/utils"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const Password = "passwordhcmosi"

type EmployeeServiceInterface interface {
	LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error
	SearchEmployees(companyID uuid.UUID, query string) (*dto.EmployeeListResponse, error)
	GetAllEmployees(companyID uuid.UUID) (*dto.EmployeeListResponse, error)
	CreateEmployee(userID uuid.UUID, companyID uuid.UUID, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error)
	UpdateEmployee(userID, employeeID, companyID uuid.UUID, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error)
	SoftDeleteEmployee(userID, employeeID uuid.UUID, companyID uuid.UUID) error
	HardDeleteEmployee(userID, companyID, employeeID uuid.UUID) error
	ImportEmployees(userID uuid.UUID, companyID uuid.UUID, reader io.Reader) (*dto.ImportEmployeeResult, error)
	ExportEmployees(userID, companyID uuid.UUID) (*excelize.File, error)
	GenerateEmployeeImportTemplate(userID, companyID uuid.UUID) (*excelize.File, error)
}

type FileWriter interface {
	Write(w http.ResponseWriter) error
}

type EmployeeService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

var _ EmployeeServiceInterface = (*EmployeeService)(nil)

func NewEmployeeService(db *gorm.DB, enforcer *casbin.Enforcer) EmployeeServiceInterface {
	return &EmployeeService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *EmployeeService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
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

func (s *EmployeeService) SearchEmployees(companyID uuid.UUID, query string) (*dto.EmployeeListResponse, error) {
	var employees []models.Employee

	q := "%" + query + "%"
	if err := s.DB.
		Preload("User").
		Joins("LEFT JOIN users ON employees.user_id = users.id").
		Where("employees.company_id = ?", companyID).
		Where(
			s.DB.Where("employees.name ILIKE ? OR employees.phone_number ILIKE ? OR employees.position ILIKE ?", q, q, q).
				Or("employees.employee_id_card ILIKE ?", q).
				Or("users.email ILIKE ?", q),
		).
		Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to search employees: %w", err)
	}

	var roles []models.Role
	if err := s.DB.Where("company_id = ?", companyID).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}
	roleIndex := make(map[string]uuid.UUID, len(roles))
	for _, r := range roles {
		roleIndex[strings.ToLower(r.Name)] = r.ID
	}

	payloads := make([]dto.EmployeePayload, 0, len(employees))
	for _, e := range employees {
		var email string
		if e.User != nil {
			email = e.User.Email
		}

		roleID := roleIndex[strings.ToLower(e.Position)]
		if roleID == uuid.Nil {
			roleID = uuid.Nil
		}

		var idCard string
		if e.EmployeeIDCard != nil {
			idCard = *e.EmployeeIDCard
		} else {
			idCard = ""
		}

		payloads = append(payloads, dto.EmployeePayload{
			ID:             e.ID,
			UserID:         derefUUID(e.UserID),
			EmployeeIDCard: idCard,
			Name:           e.Name,
			Email:          email,
			PhoneNumber:    e.PhoneNumber,
			Status:         e.Status,
			Role: dto.RolePayloadMini{
				ID:   roleID,
				Name: e.Position,
			},
			Position:   e.Position,
			DateOfJoin: e.DateOfJoin,
			CreatedAt:  e.CreatedAt,
			UpdatedAt:  e.UpdatedAt,
		})
	}

	return &dto.EmployeeListResponse{
		Message: "Employees search result",
		Data:    payloads,
	}, nil
}

func (s *EmployeeService) GetAllEmployees(companyID uuid.UUID) (*dto.EmployeeListResponse, error) {
	var employees []models.Employee

	if err := s.DB.
		Preload("User").
		Where("company_id = ?", companyID).
		Find(&employees).Error; err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}

	var roles []models.Role
	if err := s.DB.Where("company_id = ?", companyID).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}

	roleIndex := make(map[string]uuid.UUID, len(roles))
	for _, r := range roles {
		roleIndex[strings.ToLower(r.Name)] = r.ID
	}

	payloads := make([]dto.EmployeePayload, 0, len(employees))
	for _, e := range employees {
		var email string
		if e.User != nil {
			email = e.User.Email
		}

		roleID := roleIndex[strings.ToLower(e.Position)]
		if roleID == uuid.Nil {
			roleID = uuid.Nil
		}

		var idCard string
		if e.EmployeeIDCard != nil {
			idCard = *e.EmployeeIDCard
		} else {
			idCard = ""
		}

		payloads = append(payloads, dto.EmployeePayload{
			ID:             e.ID,
			UserID:         derefUUID(e.UserID),
			EmployeeIDCard: idCard,
			Name:           e.Name,
			Email:          email,
			PhoneNumber:    e.PhoneNumber,
			Status:         e.Status,
			Role: dto.RolePayloadMini{
				ID:   roleID,
				Name: e.Position,
			},
			Position:   e.Position,
			DateOfJoin: e.DateOfJoin,
			CreatedAt:  e.CreatedAt,
			UpdatedAt:  e.UpdatedAt,
		})
	}

	return &dto.EmployeeListResponse{
		Message: "Employees fetched successfully",
		Data:    payloads,
	}, nil
}

func derefUUID(u *uuid.UUID) uuid.UUID {
	if u == nil {
		return uuid.Nil
	}
	return *u
}

func (s *EmployeeService) CreateEmployee(userID uuid.UUID, companyID uuid.UUID, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
	var resp *dto.EmployeeResponse

	if req.EmployeeIDCard == "" {
		return nil, fmt.Errorf("employee_id_card is required")
	}
	idCard := &req.EmployeeIDCard

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_id = ?", req.RoleID, companyID).First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		attrs := map[string]string{
			"role":    role.Name,
			"role_id": role.ID.String(),
		}
		attrsJSON, _ := json.Marshal(attrs)

		var user models.Users
		if err := tx.Where("email = ?", req.Email).First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {

				defaultPassword := "passwordhcmosi"

				user = models.Users{
					ID:              uuid.New(),
					Email:           req.Email,
					PasswordDefault: defaultPassword,
					IsVerified:      true,
					NeedsProfile:    false,
					CompanyID:       &companyID,
					Attributes:      datatypes.JSON(attrsJSON),
					CreatedAt:       time.Now(),
					UpdatedAt:       time.Now(),
				}

				if err := tx.Create(&user).Error; err != nil {
					return fmt.Errorf("failed to create user: %w", err)
				}

				body := utils.GenerateEmployeeEmail(req.Name, req.Email, defaultPassword)
				if err := utils.SendEmail(req.Email, "Akun Anda berhasil dibuat", body); err != nil {
					return fmt.Errorf("failed to send email: %w", err)
				}
			} else {
				return fmt.Errorf("failed to query user: %w", err)
			}
		} else {
			return fmt.Errorf("user with this email already exists")
		}

		// buat employee baru
		employee := models.Employee{
			ID:             uuid.New(),
			CompanyID:      companyID,
			UserID:         &user.ID,
			EmployeeIDCard: idCard,
			Name:           req.Name,
			PhoneNumber:    req.PhoneNumber,
			Status:         ifEmpty(req.Status, "active"),
			Position:       role.Name,
			DateOfJoin:     req.DateOfJoin,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}

		if err := tx.Create(&employee).Error; err != nil {
			return fmt.Errorf("failed to create employee: %w", err)
		}

		domain := "company:" + companyID.String()
		userKey := "user:" + user.ID.String()
		roleKey := "role:" + role.Name + "_" + companyID.String()

		_, _ = s.Enforcer.AddGroupingPolicy(userKey, roleKey, domain)
		_ = s.Enforcer.SavePolicy()

		leaveTypes := []string{"annual", "sick", "unpaid"}
		leaveTypeJSON, _ := json.Marshal(leaveTypes)

		ticket := models.LeaveTicket{
			ID:          uuid.New(),
			EmployeeID:  employee.ID,
			LeaveType:   leaveTypeJSON,
			Quantity:    5,
			Used:        0,
			MaxQuantity: 5,
		}

		if err := tx.Create(&ticket).Error; err != nil {
			return fmt.Errorf("failed to create default leave ticket: %w", err)
		}

		// Logging
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		logMsg := fmt.Sprintf("create employee by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.EmployeeResponse{
			Message: "Employee created successfully",
			Data: dto.EmployeePayload{
				ID:             employee.ID,
				UserID:         user.ID,
				EmployeeIDCard: *idCard,
				Name:           employee.Name,
				Email:          user.Email,
				PhoneNumber:    employee.PhoneNumber,
				Status:         employee.Status,
				Role: dto.RolePayloadMini{
					ID:   role.ID,
					Name: role.Name,
				},
				Position:   role.Name,
				DateOfJoin: employee.DateOfJoin,
				CreatedAt:  employee.CreatedAt,
			},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func ifEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func (s *EmployeeService) UpdateEmployee(userID, employeeID, companyID uuid.UUID, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error) {
	var (
		resp         *dto.EmployeeResponse
		employee     models.Employee
		role         models.Role
		oldEmail     string
		newEmail     string
		emailChanged bool
	)

	if req.EmployeeIDCard == "" {
		return nil, fmt.Errorf("employee_id_card is required")
	}

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("User").
			Where("id = ? AND company_id = ?", employeeID, companyID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if err := tx.Where("id = ? AND company_id = ?", req.RoleID, companyID).
			First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		oldEmail = employee.User.Email
		newEmail = req.Email
		if oldEmail != newEmail {
			var count int64
			if err := tx.Model(&models.Users{}).
				Where("email = ? AND id <> ?", newEmail, employee.UserID).
				Count(&count).Error; err != nil {
				return fmt.Errorf("failed to check email uniqueness: %w", err)
			}
			if count > 0 {
				return fmt.Errorf("email already in use")
			}
			employee.User.Email = newEmail
			emailChanged = true
		}

		attrs := map[string]string{
			"role":    role.Name,
			"role_id": role.ID.String(),
		}
		if attrsJSON, err := json.Marshal(attrs); err == nil {
			employee.User.Attributes = datatypes.JSON(attrsJSON)
		}

		if err := tx.Save(&employee.User).Error; err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		employee.EmployeeIDCard = &req.EmployeeIDCard
		employee.Name = req.Name
		employee.PhoneNumber = req.PhoneNumber
		employee.Status = req.Status
		employee.Position = role.Name
		employee.DateOfJoin = req.DateOfJoin

		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed to update employee: %w", err)
		}

		// Logging
		logMsg := fmt.Sprintf("update employee by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.EmployeeResponse{
			Message: "Employee updated successfully",
			Data: dto.EmployeePayload{
				ID:             employee.ID,
				UserID:         *employee.UserID,
				EmployeeIDCard: *employee.EmployeeIDCard,
				Name:           employee.Name,
				Email:          employee.User.Email,
				PhoneNumber:    employee.PhoneNumber,
				Status:         employee.Status,
				Role: dto.RolePayloadMini{
					ID:   role.ID,
					Name: role.Name,
				},
				Position:   role.Name,
				DateOfJoin: employee.DateOfJoin,
				UpdatedAt:  employee.UpdatedAt,
			},
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	domain := "company:" + companyID.String()
	userKey := "user:" + employee.UserID.String()
	_, _ = s.Enforcer.DeleteRolesForUser(userKey, domain)
	roleKey := "role:" + role.Name + "_" + companyID.String()
	_, _ = s.Enforcer.AddGroupingPolicy(userKey, roleKey, domain)
	_ = s.Enforcer.SavePolicy()

	if emailChanged {
		oldBody := fmt.Sprintf("Hai %s,\n\nEmail akun Anda telah diubah dari %s ke %s.\n\nJika ini bukan Anda, segera hubungi admin.",
			employee.Name, oldEmail, newEmail)
		newBody := fmt.Sprintf("Hai %s,\n\nEmail akun Anda telah diganti ke alamat ini.\n\nJika ini bukan Anda, segera hubungi admin.",
			employee.Name)

		if err := utils.SendEmail(oldEmail, "Perubahan Email Akun", oldBody); err != nil {
			fmt.Printf("warning: failed to send old email notification: %v\n", err)
		}
		if err := utils.SendEmail(newEmail, "Email Akun Baru", newBody); err != nil {
			fmt.Printf("warning: failed to send new email notification: %v\n", err)
		}
	}

	return resp, nil
}

func (s *EmployeeService) SoftDeleteEmployee(userID, employeeID, companyID uuid.UUID) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee

		if err := tx.Where("id = ? AND company_id = ?", employeeID, companyID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if err := tx.Delete(&employee).Error; err != nil {
			return fmt.Errorf("failed to soft delete employee: %w", err)
		}

		if employee.UserID != nil {
			userKey := "user:" + employee.UserID.String()
			domain := "company:" + companyID.String()
			_, _ = s.Enforcer.DeleteRolesForUser(userKey, domain)
			_ = s.Enforcer.SavePolicy()
		}

		// Logging
		logMsg := fmt.Sprintf("soft delete employee by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *EmployeeService) HardDeleteEmployee(userID, companyID, employeeID uuid.UUID) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var employee models.Employee

		if err := tx.Preload("User").
			Unscoped().
			Where("company_id = ? AND id = ?", companyID, employeeID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found: %w", err)
		}

		if err := tx.Unscoped().Delete(&employee).Error; err != nil {
			return fmt.Errorf("failed to hard delete employee: %w", err)
		}

		// Logging
		logMsg := fmt.Sprintf("hard delete employee by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})
}

func (s *EmployeeService) ImportEmployees(userID, companyID uuid.UUID, reader io.Reader) (*dto.ImportEmployeeResult, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("invalid excel file: %w", err)
	}

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		return nil, fmt.Errorf("failed to read sheet: %w", err)
	}

	success := []string{}
	fail := []string{}

	for i, row := range rows {
		if i == 0 { // skip header
			continue
		}
		if len(row) < 6 {
			fail = append(fail, fmt.Sprintf("row %d incomplete", i+1))
			continue
		}

		req := dto.CreateEmployeeRequest{
			EmployeeIDCard: row[0],
			Name:           row[1],
			Email:          row[2],
			PhoneNumber:    row[3],
			Status:         ifEmpty(row[4], "active"),
		}

		roleName := row[5]

		var role models.Role
		if err := s.DB.Where("name = ? AND company_id = ?", roleName, companyID).
			First(&role).Error; err != nil {
			fail = append(fail, fmt.Sprintf("row %d: role %s not found", i+1, roleName))
			continue
		}
		req.RoleID = role.ID

		if len(row) >= 7 && row[6] != "" {
			if t, err := time.Parse("2006-01-02", row[6]); err == nil {
				req.DateOfJoin = &t
			}
		}

		_, err := s.CreateEmployee(userID, companyID, req)
		if err != nil {
			fail = append(fail, fmt.Sprintf("row %d: %s", i+1, err.Error()))
		} else {
			success = append(success, req.Email)
		}

		if len(row) < 6 {
			fail = append(fail, fmt.Sprintf("row %d incomplete", i+1))
			continue
		}
	}

	// Logging
	var employee models.Employee
	if err := s.DB.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
		employee.Name = "Unknown"
	}

	logMsg := fmt.Sprintf("import employees by: %s", employee.Name)
	if err := s.LogAction(userID, companyID, logMsg); err != nil {
		fmt.Printf("warning: failed to log action: %v\n", err)
	}

	return &dto.ImportEmployeeResult{
		Message: "import finished",
		Success: success,
		Fail:    fail,
	}, nil
}

func (s *EmployeeService) ExportEmployees(userID, companyID uuid.UUID) (*excelize.File, error) {
	var employees []models.Employee
	err := s.DB.Preload("User").
		Where("company_id = ?", companyID).
		Find(&employees).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}

	f := excelize.NewFile()
	sheet := "Employees"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"EmployeeIDCard", "Name", "Email", "PhoneNumber", "Status", "Role", "DateOfJoin"}
	for i, hname := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, hname)
	}

	for i, e := range employees {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), e.EmployeeIDCard)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), e.Name)
		if e.User != nil {
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), e.User.Email)
		}
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), e.PhoneNumber)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), e.Status)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), e.Position)
		if e.DateOfJoin != nil {
			f.SetCellValue(sheet, fmt.Sprintf("G%d", row), e.DateOfJoin.Format("2006-01-02"))
		}
	}

	// Logging
	var employee models.Employee
	if err := s.DB.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
		employee.Name = "Unknown"
	}

	logMsg := fmt.Sprintf("export employees by: %s", employee.Name)
	if err := s.LogAction(userID, companyID, logMsg); err != nil {
		fmt.Printf("warning: failed to log action: %v\n", err)
	}

	return f, nil
}

func (s *EmployeeService) GenerateEmployeeImportTemplate(userID, companyID uuid.UUID) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Template"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"EmployeeIDCard",
		"Name",
		"Email",
		"PhoneNumber",
		"Status (active/inactive)",
		"RoleName",
		"DateOfJoin (YYYY-MM-DD)",
	}

	for i, hname := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, hname)

		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
		})
		f.SetCellStyle(sheet, cell, cell, style)
	}

	exampleRow := []string{
		"EMP-001",
		"Budi Santoso",
		"budi@example.com",
		"08123456789",
		"active",
		"Staff HRD",
		"2025-01-15",
	}

	for i, val := range exampleRow {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sheet, cell, val)
	}

	// Logging
	var employee models.Employee
	if err := s.DB.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
		employee.Name = "Unknown"
	}

	logMsg := fmt.Sprintf("generate employee import template by: %s", employee.Name)
	if err := s.LogAction(userID, companyID, logMsg); err != nil {
		fmt.Printf("warning: failed to log action: %v\n", err)
	}

	return f, nil
}
