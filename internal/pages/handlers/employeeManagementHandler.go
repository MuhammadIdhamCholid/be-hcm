package handlers

import (
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EmployeeManagementHandler struct {
	EmployeeManagementService services.EmployeeManagementServiceInterface
}

func NewEmployeeManagementHandler(employeeManagementService services.EmployeeManagementServiceInterface) *EmployeeManagementHandler {
	return &EmployeeManagementHandler{
		EmployeeManagementService: employeeManagementService,
	}
}

// AssignShiftToEmployeesHandler godoc
// @Security ApiKeyAuth
// @Summary Assign shift to multiple employees
// @Description Assign a specific shift to one or more employees within the authenticated user's company.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Param payload body dto.AssignShiftRequest true "Shift assignment request"
// @Success 200 {object} dto.EmployeePayload "Shift assigned successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/assign-shift [post]
func (h *EmployeeManagementHandler) AssignShiftToEmployeesHandler(c *gin.Context) {
	var req dto.AssignShiftRequest

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	if len(req.EmployeeIDs) == 0 {
		log.Println("[ERROR] AssignShiftToEmployeesHandler - employeeIds cannot be empty")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "employeeIds cannot be empty",
			Detail:  "at least one employee must be selected",
		})
		return
	}

	resp, err := h.EmployeeManagementService.AssignShiftToEmployees(userID, employeeID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] AssignShiftToEmployeesHandler - failed to assign shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to assign shift to employees",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] AssignShiftToEmployeesHandler - assigned shift '%s' to %d employees (userID: %s, companyID: %s)", req.ShiftID, len(req.EmployeeIDs), userIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// CreateEmployeeHandler godoc
// @Security ApiKeyAuth
// @Summary Create a new employee
// @Description Create a new employee within the authenticated user's company.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Param payload body dto.EmployeeCreateRequest true "Employee creation request"
// @Success 200 {object} dto.EmployeePayload "Employee created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/create [post]
func (h *EmployeeManagementHandler) CreateEmployeeHandler(c *gin.Context) {
	var req dto.EmployeeCreateRequest

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.EmployeeManagementService.CreateEmployee(userID, employeeID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateEmployeeHandler - failed to create employee: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create employee",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CreateEmployeeHandler - created employee successfully")
	c.JSON(http.StatusOK, resp)
}

// UpdateEmployeeHandler godoc
// @Security ApiKeyAuth
// @Summary Update an employee
// @Description Update an employee's information within the authenticated user's company.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Param payload body dto.EmployeeUpdateRequest true "Employee update request"
// @Success 200 {object} dto.EmployeePayload "Employee updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/update/{employee_id} [put]
func (h *EmployeeManagementHandler) UpdateEmployeeHandler(c *gin.Context) {
	var req dto.EmployeeUpdateRequest
	param := middleware.GetEmployeeID(c)

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.EmployeeManagementService.UpdateEmployee(userID, employeeID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateEmployeeHandler - failed to update employee: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to update employee",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] UpdateEmployeeHandler - updated employee successfully")
	c.JSON(http.StatusOK, resp)
}

// DeleteEmployeeHandler godoc
// @Security ApiKeyAuth
// @Summary Delete an employee
// @Description Delete an employee from the authenticated user's company by employee ID.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Success 200 {object} dto.Success "Employee deleted successfully"
// @Failure 400 {object} dto.Error "Invalid request parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/delete/{employee_id} [delete]
func (h *EmployeeManagementHandler) DeleteEmployeeHandler(c *gin.Context) {
	param := middleware.GetEmployeeID(c)

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := h.EmployeeManagementService.DeleteEmployee(userID, employeeID, companyProfileID, ipAddress); err != nil {
		log.Printf("[ERROR] DeleteEmployeeHandler - failed to delete employee: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to delete employee",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] DeleteEmployeeHandler - deleted employee ID %s by user %s in company %s", param, userIDStr, companyIDStr)

	c.JSON(http.StatusOK, dto.Success{
		Message: fmt.Sprintf("Employee %s deleted successfully", param),
	})
}

// DataEmployeesHandler godoc
// @Security ApiKeyAuth
// @Summary Get all employees
// @Description Retrieve all employees for the authenticated user's company.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataEmployee "List of employees"
// @Failure 400 {object} dto.Error "Invalid user ID or company ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/data [get]
func (h *EmployeeManagementHandler) DataEmployeesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.EmployeeManagementService.DataEmployee(ctx, userID, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllEmployeesHandler - failed to get employees: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get employees",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] GetAllEmployeesHandler - fetched employees for user %s in company %s", userIDStr, companyIDStr)
	c.JSON(http.StatusOK, dto.DataEmployee{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DetailEmployeeHandler godoc
// @Security ApiKeyAuth
// @Summary Get employee detail
// @Description Retrieve detailed information of a specific employee by employee ID.
// @Tags Employee Management
// @Accept json
// @Produce json
// @Param employee_id path string true "Employee ID"
// @Success 200 {object} dto.EmployeePayload "Employee detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid employee ID or company ID"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 404 {object} dto.Error "Employee not found"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/employee/detail/{employee_id} [get]
func (h *EmployeeManagementHandler) DetailEmployeeHandler(c *gin.Context) {
	ctx := c.Request.Context()
	param := c.Param("employee_id")

	companyIDStr := middleware.GetCompanyProfileID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeDetailHandler - invalid company ID format: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company id format",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] GetEmployeeDetailHandler - invalid parameter employee ID format: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee id format",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.EmployeeManagementService.DetailEmployee(ctx, employeeID, companyID)
	if err != nil {
		if err.Error() == "employee not found" {
			log.Printf("[ERROR] GetEmployeeDetailHandler - employee not found: %v", err)
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "employee not found",
				Detail:  err.Error(),
			})
			return
		}

		log.Printf("[ERROR] GetEmployeeDetailHandler - failed to get employee: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get employee",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] GetEmployeeDetailHandler - fetched employee %s for company %s", param, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// GenerateEmployeeTemplateHandler godoc
// @Security ApiKeyAuth
// @Summary Generate employee template
// @Description Generate an Excel template for bulk employee import
// @Tags Employee Management
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file "Employee template generated successfully"
// @Failure 400 {object} dto.Error "Invalid company ID, user ID, or employee ID"
// @Failure 500 {object} dto.Error "Failed to generate template"
// @Router /api/employee/template [get]
func (h *EmployeeManagementHandler) GenerateEmployeeTemplateHandler(c *gin.Context) {
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - invalid employeeID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	fileBuffer, err := h.EmployeeManagementService.GenerateEmployeeTemplate(userID, employeeID, companyProfileID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] GenerateEmployeeTemplateHandler - failed to generate employee template: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to generate employee template",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] GenerateEmployeeTemplateHandler - generated employee template for company %s", companyProfileIDStr)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=EmployeeTemplate.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/octet-stream", fileBuffer.Bytes())
}

// ImportEmployeesHandler godoc
// @Security ApiKeyAuth
// @Summary Import employees from Excel
// @Description Import employees using an Excel file upload
// @Tags Employee Management
// @Accept multipart/form-data
// @Param file formData file true "Excel file"
// @Produce json
// @Success 200 {object} dto.EmployeePayload "Employees imported successfully"
// @Failure 400 {object} dto.Error "Invalid file or UUID"
// @Failure 500 {object} dto.Error "Failed to import employees"
// @Router /api/employee/import [post]
func (h *EmployeeManagementHandler) ImportEmployeesHandler(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - no file uploaded: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "file is required",
			Detail:  err.Error(),
		})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - failed to open file: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to open uploaded file",
			Detail:  err.Error(),
		})
		return
	}
	defer src.Close()

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[WARN] ImportEmployeesHandler - invalid user ID: %v", err)
	}
	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[WARN] ImportEmployeesHandler - invalid employee ID: %v", err)
	}
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[WARN] ImportEmployeesHandler - invalid company ID: %v", err)
	}

	result, err := h.EmployeeManagementService.ImportEmployees(
		userID, employeeID, companyProfileID, ipAddress, src,
	)
	if err != nil {
		log.Printf("[ERROR] ImportEmployeesHandler - failed to import employees: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to import employees",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] ImportEmployeesHandler - imported employees for company %s (file: %s)", companyProfileIDStr, fileHeader.Filename)

	c.JSON(http.StatusOK, result)
}

// ExportEmployeesHandler godoc
// @Security ApiKeyAuth
// @Summary Export employees to Excel
// @Description Export all employees of a company as an Excel file
// @Tags Employee Management
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file "Employees exported successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to export employees"
// @Router /api/employee/export [get]
func (h *EmployeeManagementHandler) ExportEmployeesHandler(c *gin.Context) {
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] ExportEmployeesHandler - invalid companyProfileID: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid company profile ID",
			"detail":  err.Error(),
		})
		return
	}

	buf, err := h.EmployeeManagementService.ExportEmployees(companyProfileID)
	if err != nil {
		log.Printf("[ERROR] ExportEmployeesHandler - failed to export employees: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to export employees",
			"detail":  err.Error(),
		})
		return
	}

	fileName := fmt.Sprintf("employees_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")

	c.Writer.Write(buf.Bytes())
}

// SearchEmployeesHandler godoc
// @Security ApiKeyAuth
// @Summary Search employees
// @Description Search employees by name or other attributes using a query string
// @Tags Employee Management
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Success 200 {object} dto.DataEmployee "Search results"
// @Failure 400 {object} dto.Error "Invalid user ID or company ID"
// @Failure 500 {object} dto.Error "Failed to search employees"
// @Router /api/employee/search [get]
func (h *EmployeeManagementHandler) SearchEmployeesHandler(c *gin.Context) {
	searchQuery := c.Query("q")

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] SearchEmployeesHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, _ := uuid.Parse(employeeIDStr)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] SearchEmployeesHandler - invalid company Profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company Profile ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.EmployeeManagementService.SearchEmployees(userID, employeeID, companyProfileID, searchQuery)
	if err != nil {
		log.Printf("[ERROR] SearchEmployeesHandler - failed to search employees: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to search employees",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] SearchEmployeesHandler - found %d employees for query '%s'", resp.Count, searchQuery)
	c.JSON(http.StatusOK, dto.DataEmployee{
		Count: resp.Count,
		Data:  resp.Data,
	})
}
