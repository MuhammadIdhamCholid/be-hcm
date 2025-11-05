package hanlder

import (
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/services/attendance"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AttendanceHandler struct {
	AttendanceService services.AttendanceServiceInterface
}

func NewAttendanceHandler(attendanceService services.AttendanceServiceInterface) *AttendanceHandler {
	return &AttendanceHandler{AttendanceService: attendanceService}
}

// CheckInHandler godoc
// @Summary      User Check-In
// @Description  Endpoint for employee check-in. If shiftId is not provided, system will auto-detect based on current time.
// @Tags         Attendance
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CheckInRequest  true  "Check-In Request"
// @Success      200      {object}  dto.AttendanceDTO
// @Failure      400      {object}  dto.AttendanceError  "Invalid request or failed to check-in"
// @Failure      401      {object}  dto.AttendanceError  "Unauthorized - invalid user or company ID"
// @Router       /api/check-in [post]
// @Security     ApiKeyAuth
func (h *AttendanceHandler) CheckInHandler(c *gin.Context) {
	var req dto.CheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	companyIDStr := middleware.GetCompanyID(c)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
			Error:  "invalid user ID",
			Detail: err.Error(),
		})
		return
	}

	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
			Error:  "invalid company ID",
			Detail: err.Error(),
		})
		return
	}

	req.UserID = userID
	req.CompanyID = companyID

	res, err := h.AttendanceService.CheckIn(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "failed to check-in",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

// CheckOutHandler godoc
// @Summary      User Check-Out
// @Description  Endpoint for employee check-out. If shiftId is not provided, system will auto-detect based on current time.
// @Tags         Attendance
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CheckOutRequest  true  "Check-Out Request"
// @Success      200      {object}  dto.AttendanceDTO
// @Failure      400      {object}  dto.AttendanceError  "Invalid request or failed to check-out"
// @Failure      401      {object}  dto.AttendanceError  "Unauthorized - missing or invalid user/company ID"
// @Router       /api/check-out [post]
// @Security     ApiKeyAuth
func (h *AttendanceHandler) CheckOutHandler(c *gin.Context) {
	var req dto.CheckOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	userIDStr := middleware.GetUserID(c)
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
			Error:  "unauthorized",
			Detail: "missing userId in token",
		})
		return
	}
	uid, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "invalid userId in token",
			Detail: err.Error(),
		})
		return
	}
	req.UserID = uid

	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
			Error:  "unauthorized",
			Detail: "missing companyId in token",
		})
		return
	}
	cid, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "invalid companyId in token",
			Detail: err.Error(),
		})
		return
	}
	req.CompanyID = cid

	res, err := h.AttendanceService.CheckOut(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "failed to check-out",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

// // UpdateStatusAttendanceHandler godoc
// // @Summary      Update Attendance Status
// // @Description  Endpoint for updating attendance status
// // @Tags         Attendance
// // @Accept       json
// // @Produce      json
// // @Param        request  body      dto.AttendanceStatusUpdateRequest  true  "Attendance Status Update Request"
// // @Success      200      {object}  dto.AttendanceDTO
// // @Failure      400      {object}  dto.AttendanceError  "Invalid request or failed to update attendance status"
// // @Failure      401      {object}  dto.AttendanceError  "Unauthorized - missing or invalid user/company ID"
// // @Router       /api/update-status-attendance [put]
// // @Security     ApiKeyAuth
// func (h *AttendanceHandler) UpdateStatusAttendanceHandler(c *gin.Context) {
//     var req dto.AttendanceStatusUpdateRequest
//     if err := c.ShouldBindJSON(&req); err != nil {
//         c.JSON(http.StatusBadRequest, dto.AttendanceError{
//             Error:  "invalid request",
//             Detail: err.Error(),
//         })
//         return
//     }

//     userIDStr := middleware.GetUserID(c)
//     if userIDStr == "" {
//         c.JSON(http.StatusUnauthorized, dto.AttendanceError{
//             Error: "unauthorized",
//             Detail: "missing userId in token",
//         })
//         return
//     }
//     userID, err := uuid.Parse(userIDStr)
//     if err != nil {
//         c.JSON(http.StatusUnauthorized, dto.AttendanceError{
//             Error: "invalid userId in token",
//             Detail: err.Error(),
//         })
//         return
//     }

//     companyIDStr := middleware.GetCompanyID(c)
//     if companyIDStr == "" {
//         c.JSON(http.StatusUnauthorized, dto.AttendanceError{
//             Error: "unauthorized",
//             Detail: "missing companyId in token",
//         })
//         return
//     }
//     companyID, err := uuid.Parse(companyIDStr)
//     if err != nil {
//         c.JSON(http.StatusUnauthorized, dto.AttendanceError{
//             Error: "invalid companyId in token",
//             Detail: err.Error(),
//         })
//         return
//     }

//     req.UserID = userID
//     req.CompanyID = companyID

//     res, err := h.AttendanceService.UpdateStatus(c.Request.Context(), req)
//     if err != nil {
//         c.JSON(http.StatusBadRequest, dto.AttendanceError{
//             Error:  "failed to update attendance status",
//             Detail: err.Error(),
//         })
//         return
//     }

//     c.JSON(http.StatusOK, res)
// }

// GetAttendancesHandler godoc
// @Summary      Get Attendances
// @Description  Endpoint for getting all attendances
// @Tags         Attendance
// @Accept       json
// @Produce      json
// @Param        limit   query     int     false  "Batas jumlah data per halaman (default 10)"
// @Param        offset  query     int     false  "Offset untuk pagination (default 0)"
// @Success      200     {array}   dto.AttendanceDTO
// @Failure      400     {object}  dto.AttendanceError  "Invalid company ID in token"
// @Failure      401     {object}  dto.AttendanceError  "Unauthorized - missing company ID"
// @Failure      500     {object}  dto.AttendanceError  "Internal server error - failed to get attendances"
// @Router       /api/attendance [get]
// @Security     ApiKeyAuth
func (h *AttendanceHandler) GetAllAttendancesHandler(c *gin.Context) {
	companyIDStr := middleware.GetCompanyID(c)
	if companyIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
			Error:  "unauthorized",
			Detail: "missing companyId in token",
		})
		return
	}
	companyID, err := uuid.Parse(companyIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
			Error:  "invalid companyId in token",
			Detail: err.Error(),
		})
		return
	}

	var userID *uuid.UUID
	if userIDStr := middleware.GetUserID(c); userIDStr != "" {
		parsed, err := uuid.Parse(userIDStr)
		if err == nil {
			userID = &parsed
		}
	}

	res, err := h.AttendanceService.GetAllAttendances(c.Request.Context(), companyID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.AttendanceError{
			Error:  "failed to fetch attendances",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AttendanceHandler) GetUserAttendancesHandler(c *gin.Context) {
	userIDStr := middleware.GetUserID(c)
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.AttendanceError{
            Error: "unauthorized",
            Detail: "missing userId in token",
        })
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.AttendanceError{
            Error: "invalid user id"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "7"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	response, err := h.AttendanceService.GetUserAttendances(c.Request.Context(), userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}
