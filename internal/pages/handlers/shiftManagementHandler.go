package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ShiftHandler struct {
	ShiftService services.ShiftServiceInterface
}

func NewShiftHandler(shiftService services.ShiftServiceInterface) *ShiftHandler {
	return &ShiftHandler{
		ShiftService: shiftService,
	}
}

// GetAttendanceRuleHandler godoc
// @ID GetAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Get attendance rule for the authenticated company
// @Description Retrieve the company's attendance rule (only one rule per company)
// @Produce json
// @Success 200 {object} dto.AttendanceRuleInfo "Attendance rule found"
// @Success 204 "No attendance rule exists"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch attendance rule"
// @Router /api/attendance-rule/data [get]
func (h *ShiftHandler) GetAttendanceRuleHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAttendanceRuleHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.GetAttendanceRule(companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAttendanceRuleHandler - failed fetch: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance rule",
			Detail:  err.Error(),
		})
		return
	}

	if resp == nil {
		c.Status(http.StatusNoContent)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateAttendanceRuleHandler godoc
// @ID CreateAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Create a new attendance rule
// @Description Create a new attendance rule for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.AttendanceRuleRequest true "Attendance Rule payload"
// @Success 201 {object} dto.AttendanceRuleInfo "Attendance rule created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to create attendance rule"
// @Router /api/attendance-rule/create [post]
func (h *ShiftHandler) CreateAttendanceRuleHandler(c *gin.Context) {
	var req dto.AttendanceRuleRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.CreateAttendanceRule(userID, companyProfileID, ipAddress, req)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceRuleHandler - failed to create attendance rule: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create attendance rule",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CreateAttendanceRuleHandler - attendance rule created successfully by user ID: %s, company ID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateAttendanceRuleHandler godoc
// @ID UpdateAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Update existing attendance rule
// @Description Update the attendance rule for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.AttendanceRuleRequest true "Attendance Rule payload"
// @Success 200 {object} dto.AttendanceRuleInfo "Attendance rule updated successfully"
// @Failure 400 {object} dto.Error "Invalid payload or IDs"
// @Failure 404 {object} dto.Error "Attendance rule does not exist"
// @Failure 500 {object} dto.Error "Failed to update attendance rule"
// @Router /api/attendance-rule/update/{attendance_rule_id} [put]
func (h *ShiftHandler) UpdateAttendanceRuleHandler(c *gin.Context) {
	var req dto.AttendanceRuleRequest

	param := c.Param("attendance_rule_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	attendanceRuleID, err := uuid.Parse(param)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid attendance rule ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.UpdateAttendanceRule(userID, attendanceRuleID, companyProfileID, ipAddress, req)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "attendance rule not found",
				Detail:  err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to update attendance rule",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteAttendanceRuleHandler godoc
// @ID DeleteAttendanceRuleHandler
// @Security BearerToken
// @Tags Attendance-Rule
// @Summary Delete attendance rule
// @Description Delete the attendance rule for the authenticated company
// @Produce json
// @Success 200 {object} dto.Success "Attendance rule deleted successfully"
// @Failure 400 {object} dto.Error "Invalid IDs"
// @Failure 404 {object} dto.Error "Attendance rule not found"
// @Failure 500 {object} dto.Error "Failed to delete attendance rule"
// @Router /api/attendance-rule/delete/{attendance_rule_id} [delete]
func (h *ShiftHandler) DeleteAttendanceRuleHandler(c *gin.Context) {
	param := c.Param("attendance_rule_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

		attendanceRuleID, err := uuid.Parse(param)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid attendance rule ID",
			Detail:  err.Error(),
		})
		return
	}

	err = h.ShiftService.DeleteAttendanceRule(userID,attendanceRuleID, companyProfileID, ipAddress)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			c.JSON(http.StatusNotFound, dto.Error{
				Message: "attendance rule not found",
				Detail:  err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to delete attendance rule",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Success{
		Message: "attendance rule deleted successfully",
	})
}

// CreateShiftHandler godoc
// @ID CreateShiftHandler
// @Security BearerToken
// @Tags Shift-Management
// @Summary Create a new shift
// @Description Create a new shift for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 201 {object} dto.ShiftInfo "Shift created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to create shift"
// @Router /api/shift/create [post]
func (h *ShiftHandler) CreateShiftHandler(c *gin.Context) {
	
	ctx := c.Request.Context()

	var req dto.ShiftRequest

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.CreateShift(ctx, userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - failed to create shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to create shift",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CreateShiftHandler - shift created successfully by user ID: %s, company ID: %s", userIDStr, companyIDStr)
	c.JSON(http.StatusCreated, resp)
}

// UpdateShiftHandler godoc
// @ID UpdateShiftHandler
// @Security BearerToken
// @Summary Update a shift
// @Description Update an existing shift by ID
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 200 {object} dto.ShiftInfo "Shift updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to update shift"
// @Router /api/shift/update/{shift_id} [put]

// func (h *ShiftHandler) UpdateShiftHandler(c *gin.Context) {
// 	param := c.Param("shift_id")

// 	userIDStr := middleware.GetUserID(c)
// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	ipAddress := c.ClientIP()
// 	if ipAddress == "" {
// 		ipAddress = "unknown"
// 	}

// 	userID, err := uuid.Parse(userIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid user ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid user ID",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	companyProfileID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	shiftID, err := uuid.Parse(param)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - invalid parameter shift ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid shift ID",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	var req dto.ShiftRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - failed to bind JSON: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid request payload",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	resp, err := h.ShiftService.UpdateShift(userID, companyProfileID, shiftID, req, ipAddress)
// 	if err != nil {
// 		log.Printf("[ERROR] UpdateShiftHandler - failed to update shift: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "failed to update shift",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] UpdateShiftHandler - shift updated successfully, shift ID: %s, company ID: %s", param, companyIDStr)
// 	c.JSON(http.StatusOK, resp)
// }

// DeleteShiftHandler godoc
// @ID DeleteShiftHandler
// @Security BearerToken
// @Summary Delete a shift
// @Description Delete a shift by ID for the authenticated company
// @Tags Shift-Management
// @Param shift_id path string true "Shift ID"
// @Produce json
// @Success 200 {object} dto.Success "Shift deleted successfully"
// @Failure 400 {object} dto.Error "Invalid shift ID or company ID"
// @Failure 500 {object} dto.Error "Failed to delete shift"
// @Router /api/shift/delete/{shift_id} [delete]
func (h *ShiftHandler) DeleteShiftHandler(c *gin.Context) {
	param := c.Param("shift_id")

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	shiftID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - invalid parameter shift ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := h.ShiftService.DeleteShift(userID, companyID, shiftID, ipAddress); err != nil {
		log.Printf("[ERROR] DeleteShiftHandler - failed to delete shift: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: " failed to delete shift",
			Detail:  err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.Success{
		Message: "shift deleted successfully",
	})
}

// DataShiftHandler godoc
// @ID DataShiftHandler
// @Security BearerToken
// @Summary Get all shifts
// @Description Retrieve all shifts for the authenticated company
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.DataShift "List of shifts retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID"
// @Failure 500 {object} dto.Error "Failed to fetch shifts"
// @Router /api/shift/data [get]
func (h *ShiftHandler) DataShiftHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.DataShift(ctx, companyID)
	if err != nil {
		log.Printf("[ERROR] DataShiftHandler - failed to fetch shifts: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch shifts",
			Detail:  err.Error()})
		return
	}

	log.Printf("[INFO] DataShiftHandler - shifts fetched successfully, company ID: %s", companyIDStr)
	c.JSON(http.StatusOK, dto.DataShift{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DetailShiftHandler godoc
// @ID DetailShiftHandler
// @Security BearerToken
// @Summary Get shift detail
// @Description Retrieve detailed information about a specific shift by ID
// @Tags Shift-Management
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Success 200 {object} dto.ShiftInfo "Shift retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company ID or shift ID"
// @Failure 404 {object} dto.Error "Shift not found"
// @Router /api/shift/detail/{shift_id} [get]
func (h *ShiftHandler) DetailShiftHandler(c *gin.Context) {
	param := c.Param("shift_id")

	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DetailShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	shiftID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DetailShiftHandler - invalid parameter shift ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.DetailShift(ctx, companyID, shiftID)
	if err != nil {
		log.Printf("[ERROR] DetailShiftHandler - failed to get shift: %v", err)
		c.JSON(http.StatusNotFound, dto.Error{
			Message: "shift not found",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] DetailShiftHandler - shift retrieved successfully, shift ID: %s, company ID: %s", shiftID, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// AssignShiftToEmployeesHandler godoc
// @ID AssignShiftToEmployees
// @Security BearerToken
// @Summary Assign shift to multiple employees
// @Description Assign a specific shift to one or more employees within the authenticated user's company.
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param payload body dto.AssignShiftRequest true "Shift assignment request"
// @Success 200 {object} dto.EmployeePayload "Shift assigned successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/assign-shift [post]
func (h *ShiftHandler) AssignShiftToEmployeesHandler(c *gin.Context) {
	var req dto.AssignShiftRequest

	ctx := c.Request.Context()

	userIDStr := middleware.GetUserID(c)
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

	resp, err := h.ShiftService.AssignShiftToEmployees(ctx, userID, companyProfileID, req, ipAddress)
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

// SwitchEmployeeShiftHandler godoc
// @ID SwitchEmployeeShift
// @Security BearerToken
// @Summary Switch employees to another shift
// @Description Switch one or more employees to a different shift within the authenticated user's company.
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param payload body dto.AssignShiftRequest true "Switch shift request"
// @Success 200 {object} dto.ShiftInfo "Shift switched successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/switch [post]
func (h *ShiftHandler) SwitchEmployeeShiftHandler(c *gin.Context) {
	var req dto.AssignShiftRequest
	ctx := c.Request.Context()

	// Ambil userID & companyProfileID dari middleware
	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)

	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] SwitchEmployeeShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] SwitchEmployeeShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] SwitchEmployeeShiftHandler - invalid request payload: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	if len(req.EmployeeIDs) == 0 {
		log.Println("[ERROR] SwitchEmployeeShiftHandler - employeeIds cannot be empty")
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "employeeIds cannot be empty",
			Detail:  "at least one employee must be selected",
		})
		return
	}

	// Panggil service switch shift
	resp, err := h.ShiftService.SwitchEmployeeShift(ctx, userID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] SwitchEmployeeShiftHandler - failed to switch shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to switch employees to shift",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] SwitchEmployeeShiftHandler - switched shift '%s' to %d employees (userID: %s, companyID: %s)", req.ShiftID, len(req.EmployeeIDs), userIDStr, companyIDStr)
	c.JSON(http.StatusOK, resp)
}


// GetAssignedShiftDataHandler godoc
// @ID GetAssignedShiftData
// @Security BearerToken
// @Summary Get shift assignment data
// @Description Returns all shifts along with assigned employees within a company.
// @Tags Shift-Management
// @Produce json
// @Success 200 {object} dto.DataAssignShift "Assigned shift data"
// @Failure 400 {object} dto.Error "Invalid request parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/assigned/data [get]

// func (h *ShiftHandler) GetAssignedShiftDataHandler(c *gin.Context) {
// 	ctx := c.Request.Context()

// 	userIDStr := middleware.GetUserID(c)
// 	userID, err := uuid.Parse(userIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - invalid user ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid user ID",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	companyIDStr := middleware.GetCompanyProfileID(c)
// 	companyID, err := uuid.Parse(companyIDStr)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - invalid company ID: %v", err)
// 		c.JSON(http.StatusBadRequest, dto.Error{
// 			Message: "invalid company ID",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	resp, err := h.ShiftService.DataAssignedShift(ctx, companyID)
// 	if err != nil {
// 		log.Printf("[ERROR] GetAssignedShiftDataHandler - failed to get assigned shift data: %v", err)
// 		c.JSON(http.StatusInternalServerError, dto.Error{
// 			Message: "failed to get assigned shift data",
// 			Detail:  err.Error(),
// 		})
// 		return
// 	}

// 	log.Printf("[INFO] GetAssignedShiftDataHandler - user '%s' retrieved assigned shift data", userID)
// 	c.JSON(http.StatusOK, resp)
// }

// RemoveEmployeesFromShiftHandler godoc
// @ID RemoveEmployeesFromShift
// @Security BearerToken
// @Summary Remove employees from a shift
// @Description Remove one or more employees from a specific shift
// @Tags Shift-Management
// @Accept json
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Param payload body dto.RemoveEmployeesFromShiftRequest true "Employee IDs to remove"
// @Success 200 {object} dto.Success "Employees removed successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or parameters"
// @Failure 401 {object} dto.Error "Unauthorized"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/shift/{shift_id}/remove-employees [post]
func (h *ShiftHandler) RemoveEmployeesFromShiftHandler(c *gin.Context) {
    var req dto.RemoveEmployeesFromShiftRequest
    ctx := c.Request.Context()

    shiftIDStr := c.Param("shift_id")
    userIDStr := middleware.GetUserID(c)
    companyIDStr := middleware.GetCompanyProfileID(c)
    ipAddress := c.ClientIP()
    if ipAddress == "" {
        ipAddress = "unknown"
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, dto.Error{
            Message: "invalid request payload",
            Detail:  err.Error(),
        })
        return
    }

    shiftID, err := uuid.Parse(shiftIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, dto.Error{
            Message: "invalid shift ID",
            Detail:  err.Error(),
        })
        return
    }

    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, dto.Error{
            Message: "invalid user ID",
            Detail:  err.Error(),
        })
        return
    }

    companyID, err := uuid.Parse(companyIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, dto.Error{
            Message: "invalid company ID",
            Detail:  err.Error(),
        })
        return
    }

    // konversi employee IDs ke UUID
    var employeeUUIDs []uuid.UUID
    for _, idStr := range req.EmployeeIDs {
        id, err := uuid.Parse(idStr)
        if err != nil {
            c.JSON(http.StatusBadRequest, dto.Error{
                Message: "invalid employee ID",
                Detail:  err.Error(),
            })
            return
        }
        employeeUUIDs = append(employeeUUIDs, id)
    }

    // panggil service
    if err := h.ShiftService.RemoveEmployeesFromShift(ctx, userID, companyID, shiftID, employeeUUIDs, ipAddress); err != nil {
        c.JSON(http.StatusBadRequest, dto.Error{
            Message: "failed to remove employees from shift",
            Detail:  err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, dto.Success{
		Message: "employees removed from shift successfully",
	})
}
