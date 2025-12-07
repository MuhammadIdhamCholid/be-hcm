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
// @ID ForgotPasswordHandler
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
		log.Printf("[ERROR] Forgot Password | Payload permintaan tidak valid: %v", err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "Payload permintaan tidak valid",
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
		log.Printf("[ERROR] Forgot Password | Gagal mengirim OTP ke email: %s \nIP: %s \nAlasan: %v", req.Email, ipAddress, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "Gagal mengirim OTP ke email",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] Forgot Password | OTP berhasil dikirim ke email: %s \nIP: %s", req.Email, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// VerifyOTPForgotPasswordHandler godoc
// @ID VerifyOTPForgotPasswordHandler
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
		log.Printf("[ERROR] Verify OTP Forgot Password | user id: %s tidak valid \nAlasan: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "user id tidak valid",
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
		log.Printf("[ERROR] Verify OTP Forgot Password | user id: %s request tidak valid \nAlasan: %v", userID, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "request tidak valid",
			Detail:  err.Error(),
		})
		return
	}

	verifyReq := dto.VerifyOTPRequest{
		OTP: req.OTP,
	}

	resp, err := h.ForgotPasswordService.VerifyOTPPassword(verifyReq, userID, ipAddress)
	if err != nil {
		log.Printf("[ERROR] Verify OTP Forgot Password | Gagal mengverifikasi OTP untuk user id: %s \nIP: %s \nOTP: %s \nAlasan: %v", userID, ipAddress, req.OTP, err)
		c.JSON(http.StatusUnauthorized, dto.Error{
			Message: "invalid OTP",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[INFO] Verify OTP Forgot Password | verifikasi OTP berhasil untuk user id: %s \nIP: %s", userID, ipAddress)
	c.JSON(http.StatusOK, resp)
}

// ResendOTPForgotPasswordHandler godoc
// @ID ResendOTPForgotPasswordHandler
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
		log.Printf("[ERROR] Resend OTP Forgot Password | user id: %s tidak valid \nAlasan: %v", userIDParam, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "user id tidak valid",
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
		log.Printf("[ERROR] Resend OTP Forgot Password | Gagal mengirim ulang OTP untuk user id: %s \nIP: %s \nAlasan: %v", userID, ipAddress , err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "gagal mengirim ulang OTP",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] Resend OTP Forgot Password | OTP berhasil dikirim ulang untuk user id: %s", userID)
	c.JSON(http.StatusOK, resp)
}

// ResetPasswordHandler godoc
// @ID ResetPasswordHandler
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
		log.Printf("[ERROR] Reset Password | Request tidak valid \nToken: %s \nAlasan: %v", token, err)
		c.JSON(http.StatusBadRequest, dto.Error{
			Message: "request tidak valid",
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
		log.Printf("[ERROR] Reset Password | Gagal mereset password \nIP: %s \ntoken: %s \nAlasan: %v", ipAddress, token, err)
		c.JSON(http.StatusInternalServerError, dto.Error{
			Message: "gagal mereset password",
			Detail:  err.Error(),
		})
		return
	}

	log.Printf("[SUCCESS] Reset Password | Password berhasil direset \nIP: %s \nToken: %s", ipAddress, token)
	c.JSON(http.StatusOK, resp)
}
