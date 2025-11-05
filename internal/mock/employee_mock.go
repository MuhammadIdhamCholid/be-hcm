package mocks

import (
	"errors"
	"io"
	"strings"
	"time"

	"hcmosi-backend/internal/dto"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// MockEmployeeService implementasi EmployeeServiceInterface untuk unit test
type MockEmployeeService struct {
    Employees  map[uuid.UUID]dto.EmployeePayload
    Logs       []string
    ForceError error
}

func NewMockEmployeeService() *MockEmployeeService {
	return &MockEmployeeService{
		Employees: make(map[uuid.UUID]dto.EmployeePayload),
		Logs:      []string{},
	}
}

// LogAction mock
func (m *MockEmployeeService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	return nil
}

// SearchEmployees mock
func (m *MockEmployeeService) SearchEmployees(companyID uuid.UUID, query string) (*dto.EmployeeListResponse, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	var result []dto.EmployeePayload
	for _, e := range m.Employees {
		if query == "" || containsIgnoreCase(e.Name, query) {
			result = append(result, e)
		}
	}
	return &dto.EmployeeListResponse{
		Message: "success",
		Data:    result,
	}, nil
}


// GetAllEmployees mock
func (m *MockEmployeeService) GetAllEmployees(companyID uuid.UUID) (*dto.EmployeeListResponse, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	var result []dto.EmployeePayload
	for _, e := range m.Employees {
		result = append(result, e)
	}
	return &dto.EmployeeListResponse{
		Message: "success",
		Data:    result,
	}, nil
}


// CreateEmployee mock
func (m *MockEmployeeService) CreateEmployee(userID uuid.UUID, companyID uuid.UUID, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
    if m.ForceError != nil {
        return nil, m.ForceError
    }

    newID := uuid.New()
    now := time.Now()

    emp := dto.EmployeePayload{
        ID:             newID,
        UserID:         userID,
        EmployeeIDCard: req.EmployeeIDCard,
        Name:           req.Name,
        Email:          req.Email,
        PhoneNumber:    req.PhoneNumber,
        Status:         req.Status,
        Role: dto.RolePayloadMini{
            ID:   req.RoleID,
            Name: "MockRole",
        },
        Position:   "MockPosition",
        DateOfJoin: req.DateOfJoin,
        CreatedAt:  now,
        UpdatedAt:  now,
    }

    m.Employees[newID] = emp

    return &dto.EmployeeResponse{
        Message: "success",
        Data:    emp,
    }, nil
}

// UpdateEmployee mock
func (m *MockEmployeeService) UpdateEmployee(userID, employeeID, companyID uuid.UUID, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error) {
    if m.ForceError != nil {
        return nil, m.ForceError
    }

    emp, ok := m.Employees[employeeID]
    if !ok {
        return nil, errors.New("employee not found")
    }

    emp.EmployeeIDCard = req.EmployeeIDCard
    emp.Name = req.Name
    emp.Email = req.Email
    emp.PhoneNumber = req.PhoneNumber
    emp.Status = req.Status
    emp.Role = dto.RolePayloadMini{
        ID:   req.RoleID,
        Name: "MockRoleUpdated",
    }
    emp.DateOfJoin = req.DateOfJoin
    emp.UpdatedAt = time.Now()

    m.Employees[employeeID] = emp

    return &dto.EmployeeResponse{
        Message: "updated",
        Data:    emp,
    }, nil
}

// SoftDeleteEmployee mock
func (m *MockEmployeeService) SoftDeleteEmployee(userID, companyID, employeeID uuid.UUID) error {
	if m.ForceError != nil {
		return m.ForceError
	}
	if _, ok := m.Employees[employeeID]; !ok {
		return errors.New("employee not found")
	}
	delete(m.Employees, employeeID)
	return nil
}


// HardDeleteEmployee mock
func (m *MockEmployeeService) HardDeleteEmployee(userID, companyID, employeeID uuid.UUID) error {
	if _, ok := m.Employees[employeeID]; !ok {
		return errors.New("employee not found")
	}
	delete(m.Employees, employeeID)
	return nil
}

// ImportEmployees mock
func (m *MockEmployeeService) ImportEmployees(userID uuid.UUID, companyID uuid.UUID, reader io.Reader) (*dto.ImportEmployeeResult, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	// Untuk mock, anggap selalu sukses
	return &dto.ImportEmployeeResult{
		Message: "success",
		Success: []string{"emp1"},
		Fail:    []string{},
	}, nil
}


// ExportEmployees mock
func (m *MockEmployeeService) ExportEmployees(userID, companyID uuid.UUID) (*excelize.File, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	f := excelize.NewFile()
	f.SetCellValue("Sheet1", "A1", "Mock Export")
	return f, nil
}


// GenerateEmployeeImportTemplate mock
func (m *MockEmployeeService) GenerateEmployeeImportTemplate(userID, companyID uuid.UUID) (*excelize.File, error) {
	if m.ForceError != nil {
		return nil, m.ForceError
	}

	f := excelize.NewFile()
	f.SetCellValue("Sheet1", "A1", "Template Header")
	return f, nil
}

// helper: case-insensitive contains
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(len(substr) == 0 || (len(s) > 0 && len(substr) > 0 &&
			(stringEqualFold(s, substr))))
}

// simple lowercase match
func stringEqualFold(s, substr string) bool {
	return (len(substr) == 0) || (len(s) > 0 && containsFold(s, substr))
}

func containsFold(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) &&
		(strings.Contains(strings.ToLower(s), strings.ToLower(substr))))
}
