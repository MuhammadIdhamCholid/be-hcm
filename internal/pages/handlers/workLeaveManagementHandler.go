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

type WorkLeaveManagementHandler struct {
	WorkLeaveManagementService services.WorkLeaveManagementServiceInterface
}

func NewWorkLeaveManagementHandler(workLeaveManagementService services.WorkLeaveManagementServiceInterface) *WorkLeaveManagementHandler {
	return &WorkLeaveManagementHandler{
		WorkLeaveManagementService: workLeaveManagementService,
	}
}

// DetailWorkLeaveHandler godoc
// @Security ApiKeyAuth
// @Summary Get work leave detail
// @Description Retrieve detailed information of a specific work leave by its ID for a company
// @Tags Work Leave Management
// @Produce json
// @Param company_id path string true "Company ID"
// @Param work_leave_id path string true "Work Leave ID"
// @Success 200 {object} dto.WorkLeavePayload "Work leave detail retrieved successfully"
// @Failure 400 {object} dto.Error "Invalid company or work leave ID"
// @Failure 500 {object} dto.Error "Failed to get work leave"
// @Router /api/work-leave-management/detail/{work_leave_id} [get]
func (h *WorkLeaveManagementHandler) DetailWorkLeaveHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyIDStr := middleware.GetCompanyProfileID(c)
	workLeaveIDStr := c.Param("work_leave_id")

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company id format",
			Detail:  err.Error(),
		})
		return
	}

	workLeaveID, err := uuid.Parse(workLeaveIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work leave id format",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.WorkLeaveManagementService.DetailWorkLeave(ctx, companyID, workLeaveID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to get work leave",
			Detail:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ApproveOrRejectWorkLeaveHandler godoc
// @Security ApiKeyAuth
// @Summary Approve or reject a work leave
// @Description Approve or reject a specific work leave request
// @Tags Work Leave Management
// @Accept json
// @Produce json
// @Param id path string true "Work Leave ID"
// @Param request body dto.ApproveWorkLeaveRequest true "Approve or reject payload"
// @Success 200 {object} dto.WorkLeavePayload "Work leave approved or rejected successfully"
// @Failure 400 {object} dto.Error "Invalid user, company, or work leave ID / invalid request body"
// @Failure 500 {object} dto.Error "Failed to approve or reject work leave"
// @Router /api/work-leave-management/approved/{work_leave_id} [put]
func (h *WorkLeaveManagementHandler) ApproveOrRejectWorkLeaveHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	workLeaveIDStr := c.Param("work_leave_id")
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] ApproveOrRejectWorkLeaveHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] ApproveOrRejectWorkLeaveHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	workLeaveID, err := uuid.Parse(workLeaveIDStr)
	if err != nil {
		log.Printf("[ERROR] ApproveOrRejectWorkLeaveHandler - invalid work leave ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid work leave ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.ApproveWorkLeaveRequest
	if err := c.ShouldBind(&req); err != nil {
		log.Printf("[ERROR] ApproveOrRejectWorkLeaveHandler - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.WorkLeaveManagementService.ApproveOrRejectWorkLeave(userID, workLeaveID, companyProfileID, req, ipAddress)
	if err != nil {
		log.Println("[ERROR] ApproveOrRejectWorkLeaveHandler - failed to approve or reject work leave:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to approve or reject work leave",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] ApproveOrRejectWorkLeaveHandler - work leave approved or rejected successfully")
	c.JSON(http.StatusOK, resp)
}

// DataWorkLeavesHandler godoc
// @Security ApiKeyAuth
// @Summary List all work leaves
// @Description Retrieve all work leave records for the authenticated company
// @Tags Work Leave Management
// @Produce json
// @Success 200 {object} dto.DataWorkLeave "Work leaves fetched successfully"
// @Failure 400 {object} dto.Error "Invalid company profile ID"
// @Failure 500 {object} dto.Error "Failed to fetch work leaves"
// @Router /api/work-leave-management/data [get]
func (h *WorkLeaveManagementHandler) DataWorkLeavesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkLeavesHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	workLeaves, err := h.WorkLeaveManagementService.DataWorkLeave(ctx, companyProfileID)
	if err != nil {
		log.Printf("[ERROR] GetAllWorkLeavesHandler - failed to fetch work leaves: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work leaves",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] GetAllWorkLeavesHandler - work leaves fetched successfully")
	c.JSON(http.StatusOK, workLeaves)
}
