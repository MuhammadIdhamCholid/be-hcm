package handlers

import (
	"net/http"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/middleware"
	services "hcmosi-backend/internal/services/auth"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

type CompleteProfileHandler struct {
    CompleteProfileService services.CompleteProfileServiceInterface
    Enforcer    *casbin.Enforcer
}

func NewCompleteProfileHandler(completeProfileService services.CompleteProfileServiceInterface, enforcer *casbin.Enforcer) *CompleteProfileHandler {
    return &CompleteProfileHandler{
		CompleteProfileService: completeProfileService,
        Enforcer:    enforcer,
    }
}

// CompleteProfileHandler completes a user's profile
// @Summary Complete User Profile
// @Description Updates a user's profile information based on the provided user ID, access token, and request data
// @Tags Complete Profile
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param Authorization header string true "Bearer token in the format 'Bearer <token>'"
// @Param request body dto.CompleteProfileRequest true "Profile completion request data"
// @Success 200 {object} dto.CompleteProfileResponse "Successful profile completion response"
// @Failure 400 {object} dto.CompleteProfileError "Invalid request payload or missing user_id example({"error":"invalid request","detail":"invalid request payload"})"
// @Failure 401 {object} dto.CompleteProfileError "Unauthorized due to missing or invalid Authorization header example({"error":"error","detail":"detail"})"
// @Failure 403 {object} dto.CompleteProfileError "Forbidden if token does not match user_id example({"error":"error","detail":"detail"})"
// @Failure 500 {object} dto.CompleteProfileError "Internal server error example({"error":"error","detail":"detail"})"
// @Router /api/complete-profile/{user_id} [post]
// @Security ApiKeyAuth
func (h *CompleteProfileHandler) CompleteProfileHandler(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, dto.CompleteProfileError{
			Error:  "unauthorized",
			Detail: "missing or invalid user_id",
		})
		return
	}

	var req dto.CompleteProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.CompleteProfileError{
			Error: "invalid request", 
			Detail: err.Error()})
		return
	}

	resp, err := h.CompleteProfileService.CompleteProfile(userID, req, h.Enforcer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.CompleteProfileError{
			Error: "failed to complete profile", 
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}