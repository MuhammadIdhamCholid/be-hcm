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

type ShiftHandler struct {
	ShiftService services.ShiftServiceInterface
}

func NewShiftHandler(shiftService services.ShiftServiceInterface) *ShiftHandler {
	return &ShiftHandler{
		ShiftService: shiftService,
	}
}

// CreateShiftHandler godoc
// @Security ApiKeyAuth
// @Tags Shift Management
// @Summary Create a new shift
// @Description Create a new shift for the authenticated company
// @Accept json
// @Produce json
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 201 {object} dto.ShiftPayload "Shift created successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to create shift"
// @Router /api/shift/create [post]
func (h *ShiftHandler) CreateShiftHandler(c *gin.Context) {
	var req dto.ShiftRequest

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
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

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateShiftHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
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

	resp, err := h.ShiftService.CreateShift(userID, employeeID, companyProfileID, req, ipAddress)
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
// @Security ApiKeyAuth
// @Summary Update a shift
// @Description Update an existing shift by ID
// @Tags Shift Management
// @Accept json
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Param payload body dto.ShiftRequest true "Shift payload"
// @Success 200 {object} dto.ShiftPayload "Shift updated successfully"
// @Failure 400 {object} dto.Error "Invalid request payload or IDs"
// @Failure 500 {object} dto.Error "Failed to update shift"
// @Router /api/shift/update/{shift_id} [put]
func (h *ShiftHandler) UpdateShiftHandler(c *gin.Context) {
	param := c.Param("shift_id")

	userIDStr := middleware.GetUserID(c)
	employeeIDStr := middleware.GetEmployeeID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(employeeIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - invalid company ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	shiftID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - invalid parameter shift ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid shift ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.ShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - failed to bind JSON: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request payload",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.ShiftService.UpdateShift(userID, employeeID, companyProfileID, shiftID, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] UpdateShiftHandler - failed to update shift: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "failed to update shift",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] UpdateShiftHandler - shift updated successfully, shift ID: %s, company ID: %s", param, companyIDStr)
	c.JSON(http.StatusOK, resp)
}

// DeleteShiftHandler godoc
// @Security ApiKeyAuth
// @Summary Delete a shift
// @Description Delete a shift by ID for the authenticated company
// @Tags Shift Management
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

	if err := h.ShiftService.DeleteShift(userID, uuid.Nil, companyID, shiftID, ipAddress); err != nil {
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
// @Security ApiKeyAuth
// @Summary Get all shifts
// @Description Retrieve all shifts for the authenticated company
// @Tags Shift Management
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
// @Security ApiKeyAuth
// @Summary Get shift detail
// @Description Retrieve detailed information about a specific shift by ID
// @Tags Shift Management
// @Produce json
// @Param shift_id path string true "Shift ID"
// @Success 200 {object} dto.ShiftPayload "Shift retrieved successfully"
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
