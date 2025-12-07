package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"
	"log"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompleteProfileHandler struct {
	CompleteProfileService services.CompleteProfileServiceInterface
	Enforcer               *casbin.Enforcer
}

func NewCompleteProfileHandler(completeProfileService services.CompleteProfileServiceInterface, enforcer *casbin.Enforcer) *CompleteProfileHandler {
	return &CompleteProfileHandler{
		CompleteProfileService: completeProfileService,
		Enforcer:               enforcer,
	}
}

// CompleteProfileHandler godoc
// @ID CompleteProfileHandler
// @Summary Complete user profile
// @Description Completes the user profile by updating necessary fields. Requires authentication.
// @Tags Complete-Profile
// @Security BearerToken
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param payload body dto.CompleteProfileRequest true "Complete Profile Request"
// @Success 200 {object} dto.AuthResponse "Profile completed successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 401 {object} dto.Error "Unauthorized or missing/invalid user_id"
// @Failure 500 {object} dto.Error "Failed to complete profile"
// @Router /api/complete-profile/{user_id} [post]
func (h *CompleteProfileHandler) CompleteProfileHandler(c *gin.Context) {
	param := c.Param("user_id")
	userID, err := uuid.Parse(param)
	if err != nil {
		log.Printf("[ERROR] CompleteProfileHandler - invalid parameter user id: %s, reason: %v", param, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user id",
			Detail:  err.Error(),
		})
		return
	}

	var req dto.CompleteProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] CompleteProfileHandler - invalid request for user id: %s, reason: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	resp, err := h.CompleteProfileService.CompleteProfile(userID, req, h.Enforcer, ipAddress)
	if err != nil {
		log.Printf("[ERROR] CompleteProfileHandler - failed to complete profile for user id: %s | IP: %s | Reason: %v", userID, ipAddress, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to complete profile",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] CompleteProfileHandler - profile completed successfully for user id: %s | IP: %s", userID, ipAddress)
	c.JSON(http.StatusOK, resp)
}
