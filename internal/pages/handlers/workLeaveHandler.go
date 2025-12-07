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

type WorkLeaveHandler struct {
	WorkLeaveService services.WorkLeaveServiceInterface
}

func NewWorkLeaveHandler(workLeaveService services.WorkLeaveServiceInterface) *WorkLeaveHandler {
	return &WorkLeaveHandler{
		WorkLeaveService: workLeaveService,
	}
}

// CreateWorkLeaveHandler godoc
// @ID CreateWorkLeaveHandler
// @Security BearerToken
// @Summary Create a work leave
// @Description Create a new work leave request for the authenticated employee
// @Tags Work-Leave
// @Accept json
// @Produce json
// @Param request body dto.CreateWorkLeaveRequest true "Work leave request payload"
// @Success 200 {object} dto.WorkLeavePayload "Work leave created successfully"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID / invalid request body"
// @Failure 500 {object} dto.Error "Failed to create work leave"
// @Router /api/work-leave/{employee_id}/create [post]
func (h *WorkLeaveHandler) CreateWorkLeaveHandler(c *gin.Context) {
	ctx := c.Request.Context()
	param := c.Param("employee_id")
	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyProfileID(c)
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid user ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.CreateWorkLeaveRequest
	if err := c.ShouldBind(&req); err != nil {
		log.Printf("[ERROR] CreateWorkLeaveHandler - invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request body",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.WorkLeaveService.CreateWorkLeave(ctx, userID, employeeID, companyID, req, ipAddress)
	if err != nil {
		log.Println("[ERROR] CreateWorkLeaveHandler - failed to create work leave:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to create work leave",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CreateWorkLeaveHandler - work leave created successfully")
	c.JSON(http.StatusOK, resp)
}

// HistoryWorkLeaveEmployeeHandler godoc
// @ID HistoryWorkLeaveEmployeeHandler
// @Tags Work-Leave
// @Summary Get work leave history of an employee
// @Description Retrieve the work leave history of the authenticated employee
// @Security BearerToken
// @Produce json
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.DataWorkLeave "Work leave history fetched successfully"
// @Failure 400 {object} dto.Error "Invalid user, employee, or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch work leave history"
// @Router /api/work-leave/history/{employee_id} [get]
func (h *WorkLeaveHandler) HistoryWorkLeaveEmployeeHandler(c *gin.Context) {
	param := c.Param("employee_id") 

	companyIDStr := middleware.GetCompanyProfileID(c)
	userIDStr := middleware.GetUserID(c)

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid parameter company ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid parameter employee ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - invalid user ID:", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user ID",
			Detail:  err.Error(),
		})
		return
	}

	resp, err := h.WorkLeaveService.HistoryWorkLeaveEmployee(c.Request.Context(), userID, employeeID, companyID)
	if err != nil {
		log.Println("[ERROR] HistoryWorkLeaveEmployeeHandler - failed to fetch work leave history:", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch work leave history",
			Detail:  err.Error(),
		})
		return
	}

	log.Println("[INFO] HistoryWorkLeaveEmployeeHandler - work leave history fetched successfully")
	c.JSON(http.StatusOK, dto.DataWorkLeave{
		Count: resp.Count,
		Data:  resp.Data,
	})
}

// DataLeaveTicketEmployeeHandler godoc
// @ID DataLeaveTicketEmployeeHandler
// @Security BearerToken
// @Summary Get leave ticket summary
// @Description Retrieve leave ticket summary (used vs max) for the authenticated employee
// @Tags Work-Leave
// @Produce json
// @Param employee_id path string true "Employee ID (UUID)"
// @Success 200 {object} dto.LeaveBalanceInfo "Leave ticket summary fetched successfully"
// @Failure 400 {object} dto.Error "Invalid employee or company ID"
// @Failure 500 {object} dto.Error "Failed to fetch leave tickets"
// @Router /api/work-leave/leave-balance/{employee_id} [get]
func (h *WorkLeaveHandler) DataLeaveTicketEmployeeHandler(c *gin.Context) {
	param := c.Param("employee_id") 
	ctx := c.Request.Context()

	companyProfileIDStr := middleware.GetCompanyProfileID(c)
	companyProfileID, err := uuid.Parse(companyProfileIDStr)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - invalid company profile ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid company profile ID",
			Detail:  err.Error(),
		})
		return
	}

	employeeID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - invalid employee ID: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid employee ID",
			Detail:  err.Error(),
		})
		return
	}

	year := time.Now().Year()

	resp, err := h.WorkLeaveService.GetLeaveBalanceByEmployeeID(ctx, companyProfileID, employeeID, year)
	if err != nil {
		log.Printf("[ERROR] DataLeaveTicketEmployeeHandler - failed to fetch leave balance: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to fetch leave balance",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] DataLeaveTicketEmployeeHandler - leave balance fetched successfully for employee %s", employeeID)
	c.JSON(http.StatusOK, resp)
}
