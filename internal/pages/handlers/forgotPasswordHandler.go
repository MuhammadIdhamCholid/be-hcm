package handlers

import (
	"humadify/internal/dto"
	"humadify/internal/pages/services"
	"humadify/internal/utils"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ForgotPasswordHandler struct {
	ForgotPasswordService services.ForgotPasswordServiceInterface
}

func NewForgotPasswordHandler(forgotPasswordService services.ForgotPasswordServiceInterface) *ForgotPasswordHandler {
	return &ForgotPasswordHandler{ForgotPasswordService: forgotPasswordService}
}

// ForgotPasswordHandler godoc
// @Tags Authentication
// @Summary Request forgot password OTP
// @Description Sends an OTP to the user's email to start the forgot password process
// @Accept json
// @Produce json
// @Param payload body dto.ForgotPasswordRequest true "Forgot Password Request"
// @Success 200 {object} dto.ForgotPasswordResponse "OTP sent successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 500 {object} dto.Error "Failed to send OTP"
// @Router /api/forgot-password [post]
func (h *ForgotPasswordHandler) ForgotPasswordHandler(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] ForgotPasswordHandler - invalid request: %v", err)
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
	resp, err := h.ForgotPasswordService.RequestForgotPassword(req, ipAddress)

	if err != nil {
		log.Printf("[ERROR] ForgotPasswordHandler - failed to send OTP for email: %s, reason: %v", req.Email, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to send OTP",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] ForgotPasswordHandler - OTP sent successfully to email: %s", req.Email)
	c.JSON(http.StatusOK, resp)
}

// VerifyOTPForgotPasswordHandler godoc
// @Tags Authentication
// @Summary Verify OTP for forgot password
// @Description Verifies the OTP sent to the user's email for password reset
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Param payload body dto.VerifyOTPRequest true "Verify OTP Request"
// @Success 200 {object} dto.VerifyOTPPasswordResponse "OTP verified successfully"
// @Failure 400 {object} dto.Error "Invalid request or user ID"
// @Failure 401 {object} dto.Error "Invalid OTP"
// @Failure 500 {object} dto.Error "Internal server error"
// @Router /api/verify-otp-forgot-password/{user_id} [post]
func (h *ForgotPasswordHandler) VerifyOTPForgotPasswordHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		log.Printf("[ERROR] VerifyOTPForgotPasswordHandler - invalid user_id: %s, reason: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid userId",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}

	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] VerifyOTPForgotPasswordHandler - invalid request for user_id: %s, reason: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid request",
			Detail:  err.Error(),
		})
		return
	}

	verifyReq := dto.VerifyOTPRequest{
		OTP: req.OTP,
	}

	resp, err := h.ForgotPasswordService.VerifyOTPPassword(verifyReq, userID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] VerifyOTPForgotPasswordHandler - OTP verification failed for user_id: %s, otp: %s, reason: %v", userID, req.OTP, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid otp",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] VerifyOTPForgotPasswordHandler - OTP verified successfully for user_id: %s", userID)
	c.JSON(http.StatusOK, resp)
}

// ResendOTPForgotPasswordHandler godoc
// @Tags Authentication
// @Summary Resend OTP for forgot password
// @Description Resends a new OTP to the user's email for password reset
// @Accept json
// @Produce json
// @Param user_id path string true "User ID"
// @Success 200 {object} dto.VerifyOTPPasswordResponse "OTP resent successfully"
// @Failure 400 {object} dto.Error "Invalid user ID"
// @Failure 500 {object} dto.Error "Failed to resend OTP"
// @Router /api/resend-otp-forgot-password/{user_id} [post]
func (h *ForgotPasswordHandler) ResendOTPForgotPasswordHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		log.Printf("[ERROR] ResendOTPForgotPasswordHandler - invalid user_id: %s, reason: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "invalid user_id",
			Detail:  err.Error(),
		})
		return
	}

	ipAddress := utils.GetIPAddress(c.Request)
	if ipAddress == "" {
		ipAddress = "unknown"
	}
	resp, err := h.ForgotPasswordService.ResendOTPPassword(userID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] ResendOTPForgotPasswordHandler - failed to resend OTP for user_id: %s, reason: %v", userID, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to resend otp",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] ResendOTPForgotPasswordHandler - OTP resent successfully for user_id: %s", userID)
	c.JSON(http.StatusOK, resp)
}

// ResetPasswordHandler godoc
// @Tags Authentication
// @Summary Reset user password
// @Description Resets the user's password using a valid token after OTP verification
// @Accept json
// @Produce json
// @Param token path string true "Reset Token"
// @Param payload body dto.ResetPasswordRequest true "Reset Password Request"
// @Success 200 {object} dto.ResetPasswordResponse "Password reset successfully"
// @Failure 400 {object} dto.Error "Invalid request"
// @Failure 500 {object} dto.Error "Failed to reset password"
// @Router /api/reset-password/{token} [post]
func (h *ForgotPasswordHandler) ResetPasswordHandler(c *gin.Context) {
	token := c.Param("token")

	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[ERROR] ResetPasswordHandler - invalid request, token: %s, reason: %v", token, err)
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
	resp, err := h.ForgotPasswordService.ResetPassword(token, req, ipAddress)
	if err != nil {
		log.Printf("[ERROR] ResetPasswordHandler - failed to reset password, token: %s, reason: %v", token, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "failed to reset password",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] ResetPasswordHandler - password reset successfully for token: %s", token)
	c.JSON(http.StatusOK, resp)
}
