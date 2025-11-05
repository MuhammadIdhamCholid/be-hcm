package handlers

import (
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/services/auth"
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
// @Summary      Forgot password - send OTP
// @Description  Mengirim OTP untuk reset password ke email user
// @Tags Authentication
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ForgotPasswordRequest  true  "Email user"
// @Success      200   {object}  dto.ForgotPasswordResponse
// @Failure      400   {object}  dto.ErrorPassword
// @Failure      500   {object}  dto.ErrorPassword
// @Router       /api/forgot-password [post]
func (h *ForgotPasswordHandler) ForgotPasswordHandler(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorPassword{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.ForgotPasswordService.RequestForgotPassword(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorPassword{
			Error:  "failed to send OTP",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// VerifyOTPForgotPasswordHandler godoc
// @Summary      Verify OTP
// @Description  Verifikasi kode OTP untuk reset password
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        body  body  dto.VerifyOTPRequest  true  "User ID and OTP"
// @Success      200   {object}  dto.VerifyOTPPasswordResponse
// @Failure      400   {object}  dto.ErrorPassword
// @Failure      401   {object}  dto.ErrorPassword
// @Router       /api/verify-otp-forgot-password/{id} [post]
func (h *ForgotPasswordHandler) VerifyOTPForgotPasswordHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorPassword{
			Error:  "invalid userId",
			Detail: err.Error(),
		})
		return
	}

	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorPassword{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	// inject userId ke DTO khusus forgot password
	verifyReq := dto.VerifyOTPForgotPasswordRequest{
		UserID: userID,
		OTP:    req.OTP,
	}

	resp, err := h.ForgotPasswordService.VerifyOTP(verifyReq)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorPassword{
			Error:  "invalid otp",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ResendOTPForgotPasswordHandler godoc
// @Summary      Resend OTP to user's email
// @Description  Send a new OTP code to the user's email for login verification
// @Tags         OTP
// @Accept       json
// @Produce      json
// @Success      200   {object}  dto.SendOTPResponse
// @Failure      400   {object}  dto.OTPError           "Invalid request"
// @Failure      500   {object}  dto.OTPError           "Failed to send OTP"
// @Router       /api/resend-otp-forgot-password/{id} [post]
func (h *ForgotPasswordHandler) ResendOTPForgotPasswordHandler(c *gin.Context) {
	userIDParam := c.Param("user_id")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.OTPError{
			Error:  "invalid user_id",
			Detail: err.Error(),
		})
		return
	}

	// call service
	resp, err := h.ForgotPasswordService.ResendOTP(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.OTPError{
			Error:  "failed to resend otp",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ResetPasswordHandler godoc
// @Summary      Reset password
// @Description  Reset password menggunakan password baru setelah OTP diverifikasi
// @Tags 		 Authentication
// @Accept       json
// @Produce      json
// @Param        token  path  string                   true  "Reset token"
// @Param        body   body  dto.ResetPasswordRequest true  "New Password & Confirm Password"
// @Success      200    {object}  dto.ResetPasswordResponse
// @Failure      400    {object}  dto.ErrorPassword
// @Failure      401    {object}  dto.ErrorPassword
// @Failure      500    {object}  dto.ErrorPassword
// @Router       /api/reset-password/{token} [post]
func (h *ForgotPasswordHandler) ResetPasswordHandler(c *gin.Context) {
	token := c.Param("token")

	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorPassword{
			Error:  "invalid request",
			Detail: err.Error(),
		})
		return
	}

	resp, err := h.ForgotPasswordService.ResetPassword(token, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorPassword{
			Error:  "failed to reset password",
			Detail: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
