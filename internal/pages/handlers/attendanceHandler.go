package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AttendanceHandler struct {
	AttendanceService services.AttendanceServiceInterface
}

func NewAttendanceHandler(attendanceService services.AttendanceServiceInterface) *AttendanceHandler {
	return &AttendanceHandler{
		AttendanceService: attendanceService,
	}
}

// CreateAttendanceHandler godoc
// @ID CreateAttendanceHandler
// @Summary Create new attendance record
// @Description Record a new employee attendance entry (check-in or check-out) for the authenticated user and company.
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Param request body dto.AttendanceRequest true "Attendance creation request payload"
// @Success 200 {object} dto.AttendancePayload "Attendance created successfully"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID / malformed request payload"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to create attendance record"
// @Router /api/attendance/create [post]
func (h *AttendanceHandler) CreateAttendanceHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	var req dto.AttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AttendanceService.CreateAttendance(userID, employeeID, companyProfileID, req)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - failed to create attendance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create attendance",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CreateAttendanceHandler - attendance record created successfully for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}

// HistoryAttendanceHandler godoc
// @ID HistoryAttendanceHandler
// @Summary Get employee attendance history
// @Description Retrieve attendance history for the authenticated employee within an optional date range.
// @Tags Attendance
// @Security BearerToken
// @Accept json
// @Produce json
// @Param startDate query string false "Start date filter (format: 2006-01-02)"
// @Param endDate query string false "End date filter (format: 2006-01-02)"
// @Success 200 {array} dto.DataAttendance "Attendance history retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid employee/company ID or date format"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch attendance history"
// @Router /api/attendance/{employee_id}/history [get]
func (h *AttendanceHandler) HistoryAttendanceHandler(c *gin.Context) {
	param := c.Param("employee_id")
	ctx := c.Request.Context()
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	// userIDStr := middleware.GetUserID(c)

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	// userID, err := uuid.Parse(userIDStr)
	// if err != nil {
	// 	log.Printf("[ERROR] HistoryAttendanceHandler - invalid user ID: %v", err)
	// 	c.JSON(http.StatusBadRequest, dto.Error{
	// 		Message: "invalid user ID",
	// 		Detail:  err.Error(),
	// 	})
	// 	return
	// }

	resp, err := h.AttendanceService.GetAttendanceHistory(ctx, companyProfileID, employeeID)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - failed to fetch attendance history: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance history",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] HistoryAttendanceHandler - attendance history fetched successfully for employee ID: %s", employeeID)
	c.JSON(http.StatusOK, resp)
}
