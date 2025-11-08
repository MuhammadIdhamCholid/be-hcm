package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"time"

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
// @Security ApiKeyAuth
// @Summary Create new attendance record
// @Description Record a new employee attendance entry (check-in or check-out) for the authenticated user and company.
// @Tags Attendance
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
		log.Printf("[ERROR] CreateAttendanceHandler - invalid user id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid employee id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee id",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - invalid company profile id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile id",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AttendanceService.CreateAttendance(
		userID,
		employeeID,
		companyProfileID,
		req,
	)
	if err != nil {
		log.Printf("[ERROR] CreateAttendanceHandler - failed to create attendance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create attendance",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// HistoryAttendanceHandler godoc
// @Security ApiKeyAuth
// @Summary Get employee attendance history
// @Description Retrieve attendance history for the authenticated employee within an optional date range.
// @Tags Attendance
// @Accept json
// @Produce json
// @Param startDate query string false "Start date filter (format: 02 January 2006)"
// @Param endDate query string false "End date filter (format: 02 January 2006)"
// @Success 200 {array} dto.DataAttendance "Attendance history retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid employee/company ID or date format"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch attendance history"
// @Router /api/attendance/history [get]
func (h *AttendanceHandler) HistoryAttendanceHandler(c *gin.Context) {
	employeeIDStr := middleware.GetEmployeeID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid employee id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee id",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - invalid company profile id: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile id",
			Detail:  err.Error(),
		})
		return
	}

	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")
	var startDate, endDate *time.Time

	loc, _ := time.LoadLocation("Asia/Jakarta")
	if startDateStr != "" && endDateStr != "" {
		start, err1 := time.ParseInLocation("23 January 2006", startDateStr, loc)
		end, err2 := time.ParseInLocation("23 January 2006", endDateStr, loc)
		if err1 != nil || err2 != nil {
			log.Println("[ERROR] HistoryAttendanceHandler - invalid date format")
			c.JSON(http.StatusBadRequest, dto.Error{
				Message: "invalid date format, use yyyy-mm-dd",
			})
			return
		}
		startDate = &start
		endDate = &end
	}

	resp, err := h.AttendanceService.HistoryAttendance(employeeID, companyProfileID, startDate, endDate)
	if err != nil {
		log.Printf("[ERROR] HistoryAttendanceHandler - failed to fetch attendance history: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance history",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] HistoryAttendanceHandler - attendance history fetched successfully")
	c.JSON(http.StatusOK, resp)
}
