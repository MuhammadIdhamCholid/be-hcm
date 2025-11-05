package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/services/work_leave"
)

type LeaveRequestHandler struct {
	Service services.LeaveRequestServiceInterface
}

// NewLeaveRequestHandler constructor
func NewWorkLeaveHandler(service services.LeaveRequestServiceInterface) *LeaveRequestHandler {
	return &LeaveRequestHandler{
		Service: service,
	}
}

// CreateLeaveRequestHandler godoc
// @Summary     Create a new leave request
// @Description Employee submits a leave request (with reason, type, dates, files)
// @Tags        Work Leave
// @Accept      json
// @Produce     json
// @Param       request body dto.LeaveRequestCreateDTO true "Leave Request Data"
// @Success     201 {object} dto.LeaveRequestResponseDTO
// @Failure     400 {object} dto.LeaveRequestError
// @Failure     401 {object} dto.LeaveRequestError
// @Router      /api/work-leave [post]
// @Security    ApiKeyAuth
func (h *LeaveRequestHandler) CreateLeaveRequestHandler(c *gin.Context) {
	var input dto.LeaveRequestCreateDTO

	// Ambil dari middleware
	companyID := middleware.GetCompanyID(c)
	employeeID := middleware.GetEmployeeID(c)

	if companyID == "" || employeeID == "" {
		c.JSON(http.StatusUnauthorized, dto.LeaveRequestError{
            Error: "unauthorized",
            Detail: "invalid user ID or company ID",
        })
		return
	}

	// Inject ke DTO
	input.CompanyID = companyID
	input.EmployeeID = employeeID

	// Bind JSON ke struct (reason, type, dates, files)
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, dto.LeaveRequestError{
            Error: "invalid request", 
            Detail: err.Error(),
        })
		return
	}

	resp, err := h.Service.CreateLeaveRequest(input)
	if err != nil {
		// Mapping error ke status code
		c.JSON(http.StatusBadRequest, dto.LeaveRequestError{
            Error : "invalid request",
            Detail: err.Error(),
        })
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// ReviewLeaveRequestHandler godoc
// @Summary     Review a leave request
// @Description Manager approves or rejects a leave request
// @Tags        Work Leave
// @Accept      json
// @Produce     json
// @Param       id      path string true "Leave Request ID"
// @Param       request body dto.LeaveRequestReviewDTO true "Review Leave Request"
// @Success     200 {object} dto.LeaveRequestResponseDTO
// @Failure     400 {object} dto.LeaveRequestError
// @Failure     401 {object} dto.LeaveRequestError
// @Router      /api/work-leave/{id}/review [put]
// @Security    ApiKeyAuth
func (h *LeaveRequestHandler) ReviewLeaveRequestHandler(c *gin.Context) {
	var input dto.LeaveRequestReviewDTO

	leaveIDStr := c.Param("id")
	leaveID, err := uuid.Parse(leaveIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.LeaveRequestError{
            Error: "invalid leave id",
            Detail: err.Error(),
        })
		return
	}

	// Bind JSON body
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, dto.LeaveRequestError{
            Error: "invalid request", 
            Detail: err.Error()})
		return
	}

	// Inject reviewer (dari token middleware)
	userID := middleware.GetUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, dto.LeaveRequestError{
            Error:"unauthorized",
            Detail: "invalid user ID",
        })
		return
	}
	input.ReviewedBy = userID

	resp, err := h.Service.ReviewLeaveRequest(leaveID, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.LeaveRequestError{
            Error: "invalid request",
            Detail: err.Error(),
        })
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetDataLeaveByUserHandler godoc
// @Summary     Get leave requests by user
// @Description Get all leave requests submitted by the logged-in employee
// @Tags        Work Leave
// @Produce     json
// @Success     200 {array} dto.LeaveRequestResponseDTO
// @Failure     401 {object} dto.LeaveRequestError
// @Router      /api/my-work-leave [get]
// @Security    ApiKeyAuth
func (h *LeaveRequestHandler) GetDataLeaveByUserHandler(c *gin.Context) {
	employeeID := middleware.GetEmployeeID(c)
	if employeeID == "" {
		c.JSON(http.StatusUnauthorized, dto.LeaveRequestError{
			Error:  "unauthorized",
			Detail: "employeeID not found in token",
		})
		return
	}

	leaveRequests, err := h.Service.GetDataLeaveByUser(employeeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.LeaveRequestError{
			Error:  "internal_error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, leaveRequests)
}

// GetDataAllLeaveRequestHandler godoc
// @Summary     Get all leave requests for a company
// @Description Admin/manager fetches all leave requests for their company
// @Tags        Work Leave
// @Produce     json
// @Success     200 {array} dto.LeaveRequestResponseDTO
// @Failure     401 {object} dto.LeaveRequestError
// @Router      /api/work-leave-data [get]
// @Security    ApiKeyAuth
func (h *LeaveRequestHandler) GetDataAllLeaveRequestHandler(c *gin.Context) {
	companyID := middleware.GetCompanyID(c)
	if companyID == "" {
		c.JSON(http.StatusUnauthorized, dto.LeaveRequestError{
			Error:  "unauthorized",
			Detail: "companyID not found in token",
		})
		return
	}

	leaveRequests, err := h.Service.GetDataAllLeaveRequest(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.LeaveRequestError{
			Error:  "internal_error",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, leaveRequests)
}
