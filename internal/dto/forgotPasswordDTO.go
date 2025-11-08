package dto

import "github.com/google/uuid"


type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"jono@example.com"`
}

type ForgotPasswordResponse struct {
	UserID  uuid.UUID `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Message string    `json:"message" example:"OTP has been sent to your email"`
}

type ResetPasswordRequest struct {
	NewPassword     string `json:"newPassword" binding:"required" example:"password"`
	ConfirmPassword string `json:"confirmPassword" binding:"required" example:"password"`
}

type ResetPasswordResponse struct {
	Message string `json:"message" example:"OTP has been sent to your email"`
}
