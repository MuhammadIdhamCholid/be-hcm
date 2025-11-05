package dto

type ErrorPassword struct {
	Error  string `json:"error" example:"Error"`
	Detail string `json:"detail" example:"Error detail"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" example:"jono@example.com"`
}

type ForgotPasswordResponse struct {
	Message string `json:"message" example:"OTP has been sent to your email"`
}

type ResetPasswordRequest struct {
	NewPassword     string `json:"newPassword" binding:"required" example:"password"`
	ConfirmPassword string `json:"confirmPassword" binding:"required" example:"password"`
}


type ResetPasswordResponse struct {
	Message string `json:"message" example:"OTP has been sent to your email"`
}
