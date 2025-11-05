package dto

import "github.com/google/uuid"

type OTPError struct {
	Error  string `json:"error" example:"failed to send otp"`
	Detail string `json:"detail" example:"error detail"`
}

type VerifyOTPRequest struct {
	OTP string `json:"otp" binding:"required,len=6"`
}

type VerifyOTPForgotPasswordRequest struct {
	UserID uuid.UUID `json:"-"` // diinject dari handler, bukan dari body
	OTP    string    `json:"otp" binding:"required,len=6"`
}

type VerifyOTPPasswordResponse struct {
	Message    string `json:"message" example:"OTP verified successfully"`
	ResetToken string `json:"resetToken" example:"jwt-token-for-reset-password"`
}

type SendOTPResponse struct {
	Message string `json:"message" example:"OTP resent successfully"`
}

type VerifyOTPResponse struct {
	AccessToken  string `json:"accessToken"`
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	NeedsProfile bool   `json:"needsProfile"`
}
