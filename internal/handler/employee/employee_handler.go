package handlers

import (
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/services/employee"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type OpenFileFuncType func(*multipart.FileHeader) (multipart.File, error)

var OpenFileFunc OpenFileFuncType = func(fh *multipart.FileHeader) (multipart.File, error) {
	return fh.Open()
}

type FileWriter interface {
	Write(w http.ResponseWriter) error
}

type ExcelFileWrapper struct {
	File *excelize.File
}

func (e *ExcelFileWrapper) Write(w http.ResponseWriter) error {
	return e.File.Write(w)
}

type EmployeeHandler struct {
	EmployeeService services.EmployeeServiceInterface
}

func NewEmployeeHandler(employeeService services.EmployeeServiceInterface) *EmployeeHandler {
	return &EmployeeHandler{
		EmployeeService: employeeService,
	}
}

// SearchEmployeesHandler searches for employees within a company
// @Summary Search Employees
// @Description Retrieves a list of employees for a specific company based on an optional search query
// @Tags Employees
// @Accept json
// @Produce json
// @Param company_id header string true "Company ID (UUID) from authentication context"
// @Param q query string false "Search query for filtering employees"
// @Success 200 {object} dto.EmployeeListResponse "Successful response with list of employees"
// @Failure 401 {object} dto.EmployeeError "Unauthorized due to invalid company ID"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/employees/search [get]
// @Security ApiKeyAuth
func (h *EmployeeHandler) SearchEmployeesHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: "company ID is required",
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID format",
			Detail: err.Error(),
		})
		return
	}

	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "empty query parameter",
			Detail: "query parameter q is required",
		})
		return
	}

	resp, err := h.EmployeeService.SearchEmployees(companyID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetAllEmployeesHandler retrieves all employees for a company
// @Summary Get All Employees
// @Description Retrieves a list of all employees associated with the authenticated company
// @Tags Employees
// @Accept json
// @Produce json
// @Success 200 {object} dto.EmployeeListResponse "Successful response with list of employees"
// @Failure 401 {object} dto.EmployeeError "Unauthorized due to invalid company ID"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/employees [get]
// @Security ApiKeyAuth
func (h *EmployeeHandler) GetAllEmployeesHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: "company ID is required",
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID format",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.EmployeeService.GetAllEmployees(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CreateEmployeeHandler creates a new employee
// @Summary Create Employee
// @Description Creates a new employee under the authenticated company. User ID and Company ID are automatically resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce json
// @Param request body dto.CreateEmployeeRequest true "Employee creation request data"
// @Success 200 {object} dto.EmployeeResponse "Successful employee creation response"
// @Failure 400 {object} dto.EmployeeError "Invalid request payload"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid or missing authentication)"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/employee [post]
// @Security ApiKeyAuth
func (h *EmployeeHandler) CreateEmployeeHandler(c *gin.Context) {
	var req dto.CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.EmployeeService.CreateEmployee(userID, companyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateEmployeeHandler updates an existing employee
// @Summary Update Employee
// @Description Updates an employee's details for a specific company. Employee ID and Company ID are automatically resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce json
// @Param request body dto.UpdateEmployeeRequest true "Employee update request data"
// @Success 200 {object} dto.EmployeeResponse "Successful employee update response"
// @Failure 400 {object} dto.EmployeeError "Invalid request payload or employee ID"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid or missing authentication)"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/companies/{company_id}/employee/{employee_id} [put]
// @Security ApiKeyAuth
func (h *EmployeeHandler) UpdateEmployeeHandler(c *gin.Context) {
	// ambil param
	userIDParam := middleware.GetUserID(c)
	companyIDParam := middleware.GetCompanyID(c)
	employeeIDParam := middleware.GetEmployeeID(c)

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}
	employeeID, err := uuid.Parse(employeeIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid employee ID",
			Detail: err.Error(),
		})
		return
	}

	// bind body
	var req dto.UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid request payload",
			Detail: err.Error(),
		})
		return
	}

	// panggil service
	resp, err := h.EmployeeService.UpdateEmployee(userID, employeeID, companyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	// success
	c.JSON(http.StatusOK, resp)
}

// SoftDeleteEmployeeHandler soft deletes an employee
// @Summary Soft Delete Employee
// @Description Marks an employee as deleted (soft delete) for a company. Employee ID and Company ID are resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string "Successful soft delete response"
// @Failure 400 {object} dto.EmployeeError "Invalid employee ID or company ID"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid or missing authentication)"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/employee [delete]
// @Security ApiKeyAuth
func (h *EmployeeHandler) SoftDeleteEmployeeHandler(c *gin.Context) {
	userIDParam := middleware.GetUserID(c)
	employeeIDParam := middleware.GetEmployeeID(c)
	companyIDParam := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid user id",
			Detail: err.Error(),
		})
		return
	}
	cid, err := uuid.Parse(companyIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid company id",
			Detail: err.Error(),
		})
		return
	}

	eid, err := uuid.Parse(employeeIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid employee id",
			Detail: err.Error(),
		})
		return
	}

	if err := h.EmployeeService.SoftDeleteEmployee(userID, cid, eid); err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "employee soft deleted successfully"})
}

// HardDeleteEmployeeHandler permanently deletes an employee
// @Summary Hard Delete Employee
// @Description Permanently deletes an employee from a company. Employee ID and Company ID are resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string "Successful hard delete response"
// @Failure 400 {object} dto.EmployeeError "Invalid employee ID or company ID"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid or missing authentication)"
// @Failure 500 {object} dto.EmployeeError "Internal server error"
// @Router /api/employee/permanent [delete]
// @Security ApiKeyAuth
func (h *EmployeeHandler) HardDeleteEmployeeHandler(c *gin.Context) {
	userIDParam := middleware.GetUserID(c)
	employeeIDParam := middleware.GetEmployeeID(c)
	companyIDParam := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid user id",
			Detail: err.Error(),
		})
		return
	}
	cid, err := uuid.Parse(companyIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid company id",
			Detail: err.Error(),
		})
		return
	}

	eid, err := uuid.Parse(employeeIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid employee id",
			Detail: err.Error(),
		})
		return
	}

	if err := h.EmployeeService.HardDeleteEmployee(userID, cid, eid); err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "employee hard deleted successfully"})
}

// ImportEmployeesHandler imports employees from an uploaded file
// @Summary Import Employees
// @Description Imports employee data from an uploaded Excel file for a specific company. User ID and Company ID are resolved from the authentication context.
// @Tags Employees
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel file containing employee data"
// @Success 200 {object} map[string]interface{} "Successful import response"
// @Failure 400 {object} dto.EmployeeError "Missing or invalid file"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid user ID or company ID)"
// @Failure 500 {object} dto.EmployeeError "Internal server error or failed to open file"
// @Router /api/employee/import [post]
// @Security ApiKeyAuth
func (h *EmployeeHandler) ImportEmployeesHandler(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "file is required",
			Detail: err.Error(),
		})
		return
	}

	src, err := OpenFileFunc(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "failed to open file",
			Detail: err.Error(),
		})
		return
	}
	defer src.Close()

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	result, err := h.EmployeeService.ImportEmployees(userID, companyID, src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ExportEmployeesHandler exports employees to an Excel file
// @Summary Export Employees
// @Description Generates and downloads an Excel file containing employee data for a specific company. User ID and Company ID are resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} binary "Excel file containing employee data"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid user ID or company ID)"
// @Failure 500 {object} dto.EmployeeError "Internal server error or failed to write file"
// @Router /api/employee/export [get]
// @Security ApiKeyAuth
func (h *EmployeeHandler) ExportEmployeesHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	userID, _ := uuid.Parse(userIDStr)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.EmployeeError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	file, err := h.EmployeeService.ExportEmployees(userID, companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="employees.xlsx"`)
	c.Header("File-Name", "employees.xlsx")

	if err := file.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "failed to write file",
			Detail: err.Error(),
		})
	}
}

// DownloadEmployeeTemplateHandler generates and downloads an employee import template
// @Summary Download Employee Import Template
// @Description Generates an Excel template for importing employees. User ID and Company ID are resolved from the authentication context.
// @Tags Employees
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} binary "Excel file containing the employee import template"
// @Failure 401 {object} dto.EmployeeError "Unauthorized (invalid user ID or company ID)"
// @Failure 500 {object} dto.EmployeeError "Internal server error or failed to write file"
// @Router /api/employee/template [get]
// @Security ApiKeyAuth
func (h *EmployeeHandler) DownloadEmployeeTemplateHandler(c *gin.Context) {
	userIDParam := middleware.GetUserID(c)
	companyIDParam := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid user id",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.EmployeeError{
			Error:  "invalid company id",
			Detail: err.Error(),
		})
		return
	}

	// sekarang file implement FileWriter
	file, err := h.EmployeeService.GenerateEmployeeImportTemplate(userID, companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "internal server error",
			Detail: err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="employee_import_template.xlsx"`)
	c.Header("File-Name", "employee_import_template.xlsx")

	if err := file.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, dto.EmployeeError{
			Error:  "failed to write file",
			Detail: err.Error(),
		})
	}
}
