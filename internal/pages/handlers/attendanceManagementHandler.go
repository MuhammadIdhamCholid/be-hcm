package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/middleware"
	"humadify/internal/pages/services"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AttendanceManagementHandler struct {
	AttendanceManagementService services.AttendanceManagementServiceInterface
}

func NewAttendanceManagementHandler(attendanceManagementService services.AttendanceManagementServiceInterface) *AttendanceManagementHandler {
	return &AttendanceManagementHandler{
		AttendanceManagementService: attendanceManagementService,
	}
}

// DataAttendanceHandler godoc
// @Security ApiKeyAuth
// @Summary Get all attendance records by company
// @Description Retrieve a list of all employee attendance records associated with the authenticated company profile.
// @Tags Attendance Management
// @Accept json
// @Produce json
// @Success 200 {object} dto.DataAttendance "List of attendance records retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to fetch attendance records"
// @Router /api/attendance/data [get]
func (h *AttendanceManagementHandler) DataAttendanceHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DataAttendanceHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AttendanceManagementService.DataAttendance(companyID)
	if err != nil {
		log.Printf("[ERROR] DataAttendanceHandler - failed to fetch attendance records: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch attendance records",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] DataAttendanceHandler - fetched %d attendance records", resp.Count)
	c.JSON(http.StatusOK, dto.DataAttendance{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// SearchAttendanceHandler godoc
// @Security ApiKeyAuth
// @Summary Search attendance records
// @Description Search and filter employee attendance records by name, date, type, or status for the authenticated company.
// @Tags Attendance Management
// @Accept json
// @Produce json
// @Param q query string false "Search keyword (e.g., employee name)"
// @Param date query string false "Filter by date (format: 02 January 2006)"
// @Param type query string false "Filter by attendance type (e.g., check-in, check-out)"
// @Param status query string false "Filter by attendance status (e.g., present, late, absent)"
// @Success 200 {object} dto.DataAttendance "Filtered attendance records retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid or missing company profile ID"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to search attendance records"
// @Router /api/attendance/search [get]
func (h *AttendanceManagementHandler) SearchAttendanceHandler(c *gin.Context) {
	searchQuery := c.Query("q")
	date := c.Query("date")
	attendanceType := c.Query("type")
	status := c.Query("status")

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] SearchAttendanceHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.AttendanceManagementService.SearchAttendanceEmployee(
		companyProfileID,
		searchQuery,
		date,
		attendanceType,
		status,
	)
	if err != nil {
		log.Printf("[ERROR] SearchAttendanceHandler - failed to search attendance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to search attendance",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] SearchAttendanceHandler - found %d attendance records for query '%s'", resp.Count, searchQuery)
	c.JSON(http.StatusOK, dto.DataAttendance{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// FilterAttendanceByMonthHandler godoc
// @Security ApiKeyAuth
// @Summary Filter attendance records by month and year
// @Description Retrieve employee attendance records for a specific month and year within a company.
// @Tags Attendance Management
// @Accept json
// @Produce json
// @Param month query int true "Month (1–12)"
// @Param year query int true "Year (e.g., 2025)"
// @Success 200 {object} dto.DataAttendance "Attendance records filtered successfully"
// @Failure 400 {object} dto.Error "Invalid company profile ID or invalid month/year parameter"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to filter attendance by month"
// @Router /api/attendance/filter-month [get]
func (h *AttendanceManagementHandler) FilterAttendanceByMonthHandler(c *gin.Context) {
	monthStr := c.Query("month") // contoh: 11
	yearStr := c.Query("year")   // contoh: 2025

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	month, _ := strconv.Atoi(monthStr)
	year, _ := strconv.Atoi(yearStr)

	if month < 1 || month > 12 || year <= 0 {
		log.Printf("[ERROR] FilterAttendanceByMonthHandler - invalid month/year: month=%d year=%d", month, year)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid month or year parameter",
			Detail:  "month must be 1-12 and year must be a positive number",
		})
		return
	}

	resp, err := h.AttendanceManagementService.FilterAttendanceByMonth(companyProfileID, month, year)
	if err != nil {
		log.Printf("[ERROR] FilterAttendanceByMonthHandler - failed to filter attendance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to filter attendance by month",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] FilterAttendanceByMonthHandler - found %d records for %d-%02d", resp.Count, year, month)
	c.JSON(http.StatusOK, dto.DataAttendance{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DownloadAttendancesHandler godoc
// @Security ApiKeyAuth
// @Summary Download employee attendance records
// @Description Download attendance data for a company within a specific date range or filter, in PDF or CSV format.
// @Tags Attendance Management
// @Accept json
// @Produce application/pdf
// @Produce text/csv
// @Param startDate query string false "Start date (format: 2006-01-02)"
// @Param endDate query string false "End date (format: 2006-01-02)"
// @Param format query string true "Download format (pdf or csv)" Enums(pdf, csv)
// @Success 200 {file} file "Attendance data file (PDF or CSV)"
// @Failure 400 {object} dto.Error "Invalid company ID or invalid request query"
// @Failure 401 {object} dto.Error "Unauthorized access"
// @Failure 500 {object} dto.Error "Failed to download attendance data"
// @Router /api/attendance/download [get]
func (h *AttendanceManagementHandler) DownloadAttendancesHandler(c *gin.Context) {
	var req dto.AttendanceDownloadRequest
	companyIDStr := middleware.GetCompanyProfileID(c)
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] DownloadAttendance - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("[ERROR] DownloadAttendance - invalid request: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	data, filename, err := h.AttendanceManagementService.DownloadAttendances(companyID, &req)
	if err != nil {
		log.Printf("[ERROR] DownloadAttendance - failed to download attendance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to download attendance",
			Detail:  err.Error(),
		})
		return
	}

	contentType := "application/pdf"
	if req.Format == "csv" {
		contentType = "text/csv"
	}

	log.Printf("[INFO] DownloadAttendance - downloaded %d records to %s", len(data), filename)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, contentType, data)
}
