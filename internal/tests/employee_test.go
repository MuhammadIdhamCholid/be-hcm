package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/handler/employee"
	mocks "hcmosi-backend/internal/mock"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/xuri/excelize/v2"
)

// custom middleware mock untuk inject userID dan companyID
func setContextAll(userID, companyID, employeeID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Set("company_id", companyID)
		c.Set("employee_id", employeeID)
		c.Next()
	}
}


func TestCreateEmployeeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()

	tests := []struct {
		name           string
		userID         string
		companyID      string
		payload        dto.CreateEmployeeRequest
		mockError      error
		expectedStatus int
	}{
		{
			name:      "success",
			userID:    validUserID.String(),
			companyID: validCompanyID.String(),
			payload: dto.CreateEmployeeRequest{
				EmployeeIDCard: "12345",
				Name:           "Jono",
				Email:          "jono@example.com",
				PhoneNumber:    "08123456789",
				Status:         "aktif",
				RoleID:         uuid.New(),
				DateOfJoin:     ptrTime(time.Now()),
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid payload",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			payload:        dto.CreateEmployeeRequest{}, // kosong → gagal bind
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "invalid user ID",
			userID:    "not-a-uuid",
			companyID: validCompanyID.String(),
			payload: dto.CreateEmployeeRequest{
				EmployeeIDCard: "12345",
				Name:           "Jono",
				Email:          "jono@example.com",
				PhoneNumber:    "08123456789",
				Status:         "aktif",
				RoleID:         uuid.New(),
				DateOfJoin:     ptrTime(time.Now()),
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "invalid company ID",
			userID:    validUserID.String(),
			companyID: "not-a-uuid",
			payload: dto.CreateEmployeeRequest{
				EmployeeIDCard: "12345",
				Name:           "Jono",
				Email:          "jono@example.com",
				PhoneNumber:    "08123456789",
				Status:         "aktif",
				RoleID:         uuid.New(),
				DateOfJoin:     ptrTime(time.Now()),
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "service error",
			userID:    validUserID.String(),
			companyID: validCompanyID.String(),
			payload: dto.CreateEmployeeRequest{
				EmployeeIDCard: "12345",
				Name:           "Jono",
				Email:          "jono@example.com",
				PhoneNumber:    "08123456789",
				Status:         "aktif",
				RoleID:         uuid.New(),
				DateOfJoin:     ptrTime(time.Now()),
			},
			mockError:      errors.New("mock service error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService := mocks.NewMockEmployeeService()
			mockService.ForceError = tc.mockError
			handler := &handlers.EmployeeHandler{EmployeeService: mockService}

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, ""))
			router.POST("/employees", handler.CreateEmployeeHandler)

			body, _ := json.Marshal(tc.payload)
			req := httptest.NewRequest(http.MethodPost, "/employees", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
		})
	}
}

// helper untuk pointer time.Time
func ptrTime(t time.Time) *time.Time {
	return &t
}

func TestUpdateEmployeeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()
	validEmployeeID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	// seed employee
	mockService.Employees[validEmployeeID] = dto.EmployeePayload{
		ID:             validEmployeeID,
		UserID:         validUserID,
		EmployeeIDCard: "12345",
		Name:           "OldName",
		Email:          "old@example.com",
		PhoneNumber:    "08123456789",
		Status:         "aktif",
		Role:           dto.RolePayloadMini{ID: uuid.New(), Name: "OldRole"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		employeeID     string
		payload        interface{}
		mockError      error
		expectedStatus int
	}{
		{
			name:       "success update employee",
			userID:     validUserID.String(),
			companyID:  validCompanyID.String(),
			employeeID: validEmployeeID.String(),
			payload: dto.UpdateEmployeeRequest{
				EmployeeIDCard: "99999",
				Name:           "NewName",
				Email:          "new@example.com",
				PhoneNumber:    "08123456780",
				Status:         "nonaktif",
				RoleID:         uuid.New(),
				DateOfJoin:     nil,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid user id",
			userID:         "invalid-uuid",
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			payload:        dto.UpdateEmployeeRequest{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			employeeID:     validEmployeeID.String(),
			payload:        dto.UpdateEmployeeRequest{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid employee id",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     "invalid-uuid",
			payload:        dto.UpdateEmployeeRequest{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid request payload (string instead of object)",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			payload:        "not-a-valid-json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "employee not found",
			userID:     validUserID.String(),
			companyID:  validCompanyID.String(),
			employeeID: uuid.New().String(),
			payload: dto.UpdateEmployeeRequest{
				EmployeeIDCard: "99999",
				Name:           "NotFound",
				Email:          "nf@example.com",
				PhoneNumber:    "0811111111",
				Status:         "aktif",
				RoleID:         uuid.New(),
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:       "force internal error",
			userID:     validUserID.String(),
			companyID:  validCompanyID.String(),
			employeeID: validEmployeeID.String(),
			payload: dto.UpdateEmployeeRequest{
				EmployeeIDCard: "55555",
				Name:           "ErrorName",
				Email:          "err@example.com",
				PhoneNumber:    "0800000000",
				Status:         "aktif",
				RoleID:         uuid.New(),
			},
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError // inject error kalau ada

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, tc.employeeID))
			router.PUT("/employees/:id", handler.UpdateEmployeeHandler)

			body, _ := json.Marshal(tc.payload)
			req := httptest.NewRequest(http.MethodPut, "/employees/"+tc.employeeID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
		})
	}
}

func TestSoftDeleteEmployeeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()
	validEmployeeID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	// seed employee
	mockService.Employees[validEmployeeID] = dto.EmployeePayload{
		ID:             validEmployeeID,
		UserID:         validUserID,
		EmployeeIDCard: "12345",
		Name:           "ToDelete",
		Email:          "del@example.com",
		PhoneNumber:    "08123456789",
		Status:         "aktif",
		Role:           dto.RolePayloadMini{ID: uuid.New(), Name: "Role"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		employeeID     string
		mockError      error
		expectedStatus int
	}{
		{
			name:           "success soft delete employee",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid user id",
			userID:         "invalid-uuid",
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid employee id",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "employee not found",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     uuid.New().String(),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "force internal error",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, tc.employeeID))
			router.DELETE("/employees/:id", handler.SoftDeleteEmployeeHandler)

			req := httptest.NewRequest(http.MethodDelete, "/employees/"+tc.employeeID, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
		})
	}
}

func TestHardDeleteEmployeeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()
	validEmployeeID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	// seed employee
	mockService.Employees[validEmployeeID] = dto.EmployeePayload{
		ID:             validEmployeeID,
		UserID:         validUserID,
		EmployeeIDCard: "ABCDE",
		Name:           "HardDelete",
		Email:          "hard@example.com",
		PhoneNumber:    "08123456789",
		Status:         "aktif",
		Role:           dto.RolePayloadMini{ID: uuid.New(), Name: "Role"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		employeeID     string
		mockError      error
		expectedStatus int
	}{
		{
			name:           "success hard delete employee",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid user id",
			userID:         "invalid-uuid",
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			employeeID:     validEmployeeID.String(),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid employee id",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "employee not found",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     uuid.New().String(),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "force internal error",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			employeeID:     validEmployeeID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, tc.employeeID))
			router.DELETE("/employees/hard/:id", handler.HardDeleteEmployeeHandler)

			req := httptest.NewRequest(http.MethodDelete, "/employees/hard/"+tc.employeeID, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.expectedStatus == http.StatusOK {
				// pastikan employee benar-benar terhapus
				_, exists := mockService.Employees[validEmployeeID]
				assert.False(t, exists, "employee should be removed from mock map")
			}
		})
	}
}

func TestGetAllEmployeesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validCompanyID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	// seed employee
	emp1 := dto.EmployeePayload{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		EmployeeIDCard: "1111",
		Name:           "Alice",
		Email:          "alice@example.com",
		PhoneNumber:    "081111111",
		Status:         "aktif",
		Role:           dto.RolePayloadMini{ID: uuid.New(), Name: "Dev"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	emp2 := dto.EmployeePayload{
		ID:             uuid.New(),
		UserID:         uuid.New(),
		EmployeeIDCard: "2222",
		Name:           "Bob",
		Email:          "bob@example.com",
		PhoneNumber:    "082222222",
		Status:         "nonaktif",
		Role:           dto.RolePayloadMini{ID: uuid.New(), Name: "QA"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	mockService.Employees[emp1.ID] = emp1
	mockService.Employees[emp2.ID] = emp2

	tests := []struct {
		name           string
		companyID      string
		mockError      error
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "success get all employees",
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "missing company id",
			companyID:      "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid company id format",
			companyID:      "invalid-uuid",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "force internal error",
			companyID:      validCompanyID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll("", tc.companyID, ""))
			router.GET("/employees", handler.GetAllEmployeesHandler)

			req := httptest.NewRequest(http.MethodGet, "/employees", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.expectedStatus == http.StatusOK {
				var resp dto.EmployeeListResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Len(t, resp.Data, tc.expectedCount)
			}
		})
	}
}

func TestSearchEmployeesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validCompanyID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	// seed employees
	emp1 := dto.EmployeePayload{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		Name:      "Alice Johnson",
		Email:     "alice@example.com",
		Status:    "aktif",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	emp2 := dto.EmployeePayload{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		Name:      "Bob Smith",
		Email:     "bob@example.com",
		Status:    "aktif",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockService.Employees[emp1.ID] = emp1
	mockService.Employees[emp2.ID] = emp2

	tests := []struct {
		name           string
		companyID      string
		queryParam     string
		mockError      error
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "success search employees by name",
			companyID:      validCompanyID.String(),
			queryParam:     "Alice",
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "empty query parameter",
			companyID:      validCompanyID.String(),
			queryParam:     "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing company id",
			companyID:      "",
			queryParam:     "Alice",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid company id format",
			companyID:      "invalid-uuid",
			queryParam:     "Alice",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "force internal error",
			companyID:      validCompanyID.String(),
			queryParam:     "Bob",
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll("", tc.companyID, ""))
			router.GET("/employees/search", handler.SearchEmployeesHandler)

			req := httptest.NewRequest(http.MethodGet, "/employees/search?q="+tc.queryParam, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.expectedStatus == http.StatusOK {
				var resp dto.EmployeeListResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				assert.NoError(t, err)
				assert.Len(t, resp.Data, tc.expectedCount)
			}
		})
	}
}

func TestImportEmployeesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		overrideOpen   bool
		openErr        error
		noFile         bool
		mockError      error
		expectedStatus int
	}{
		{
			name:           "success import employees",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing file",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			noFile:         true,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "failed to open file",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			overrideOpen:   true,
			openErr:        errors.New("open error"),
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "invalid user id",
			userID:         "invalid-uuid",
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "force internal error",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			// override OpenFileFunc kalau perlu
			if tc.overrideOpen {
				original := handlers.OpenFileFunc
				handlers.OpenFileFunc = func(_ *multipart.FileHeader) (multipart.File, error) {
					return nil, tc.openErr
				}
				defer func() { handlers.OpenFileFunc = original }()
			}

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, ""))
			router.POST("/employees/import", handler.ImportEmployeesHandler)

			var req *http.Request
			if tc.noFile {
				req = httptest.NewRequest(http.MethodPost, "/employees/import", nil)
				req.Header.Set("Content-Type", "multipart/form-data")
			} else {
				body := &bytes.Buffer{}
				writer := multipart.NewWriter(body)

				part, _ := writer.CreateFormFile("file", "test.csv")
				part.Write([]byte("id,name,email\n1,Alice,alice@example.com")) // dummy CSV

				writer.Close()

				req = httptest.NewRequest(http.MethodPost, "/employees/import", body)
				req.Header.Set("Content-Type", writer.FormDataContentType())
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
		})
	}
}

func TestExportEmployeesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		mockError      error
		expectedStatus int
		expectFile     bool
	}{
		{
			name:           "success export employees",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusOK,
			expectFile:     true,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "service error",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, ""))
			router.GET("/employees/export", handler.ExportEmployeesHandler)

			req := httptest.NewRequest(http.MethodGet, "/employees/export", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.expectFile {
				// cek header file
				assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", rec.Header().Get("Content-Type"))
				assert.Equal(t, `attachment; filename="employees.xlsx"`, rec.Header().Get("Content-Disposition"))

				// coba parse excel hasil response
				f, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
				assert.NoError(t, err)
				val, err := f.GetCellValue("Sheet1", "A1")
				assert.NoError(t, err)
				assert.Equal(t, "Mock Export", val)
			}
		})
	}
}

func TestDownloadEmployeeTemplateHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validUserID := uuid.New()
	validCompanyID := uuid.New()

	mockService := mocks.NewMockEmployeeService()
	handler := &handlers.EmployeeHandler{EmployeeService: mockService}

	tests := []struct {
		name           string
		userID         string
		companyID      string
		mockError      error
		expectedStatus int
		expectFile     bool
	}{
		{
			name:           "success download template",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusOK,
			expectFile:     true,
		},
		{
			name:           "invalid user id",
			userID:         "invalid-uuid",
			companyID:      validCompanyID.String(),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid company id",
			userID:         validUserID.String(),
			companyID:      "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "service error",
			userID:         validUserID.String(),
			companyID:      validCompanyID.String(),
			mockError:      errors.New("forced error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockService.ForceError = tc.mockError

			router := gin.New()
			router.Use(setContextAll(tc.userID, tc.companyID, ""))
			router.GET("/employees/template", handler.DownloadEmployeeTemplateHandler)

			req := httptest.NewRequest(http.MethodGet, "/employees/template", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.expectFile {
				// cek header
				assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", rec.Header().Get("Content-Type"))
				assert.Equal(t, `attachment; filename="employee_import_template.xlsx"`, rec.Header().Get("Content-Disposition"))

				// cek isi excel
				f, err := excelize.OpenReader(bytes.NewReader(rec.Body.Bytes()))
				assert.NoError(t, err)
				val, err := f.GetCellValue("Sheet1", "A1")
				assert.NoError(t, err)
				assert.Equal(t, "Template Header", val)
			}
		})
	}
}
