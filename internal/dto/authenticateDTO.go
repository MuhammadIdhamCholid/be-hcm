package dto

//
// ────────────────────────────────────────────────
//   AUTH REQUEST DTO
// ────────────────────────────────────────────────
//

// login email and password
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"jono@example.com"`
	Password string `json:"password" binding:"required" example:"password"`
}

// login with OAuth (Google)
type OAuthLoginRequest struct {
	Token string `json:"token" binding:"required"`
}

// Verify OTP
type VerifyOTPRequest struct {
	OTP string `json:"otp" binding:"required,len=6"`
}

//
// ────────────────────────────────────────────────
//   USER PAYLOAD (COMMON STRUCTS)
// ────────────────────────────────────────────────
//

type UserPayload struct {
	UserID     string `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	EmployeeID string `json:"employeeId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	CompanyID  string `json:"companyId,omitempty" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	RoleID     string `json:"roleId,omitempty" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name       string `json:"name" example:"Jono"`
	Email      string `json:"email" example:"jono@example.com"`
	Role       string `json:"role" example:"admin"`
	IsVerified bool   `json:"isVerified"`
}

//
// ────────────────────────────────────────────────
//   AUTH RESPONSE DTO
// ────────────────────────────────────────────────
//

// response login
type LoginResponse struct {
	IsNew        bool        `json:"isNew"`
	RequiresOTP  bool        `json:"requiresOTP"`
	NeedsProfile bool        `json:"needsProfile"`
	Data         UserPayload `json:"data"`
}

// response verify otp
type VerifyOTPResponse struct {
	AccessToken  string `json:"accessToken"`
	UserID       string `json:"userId"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	NeedsProfile bool   `json:"needsProfile"`
}

// response verify otp
type VerifyOTPPasswordResponse struct {
	Message    string `json:"message" example:"OTP verified successfully"`
	ResetToken string `json:"resetToken" example:"jwt-token-for-reset-password"`
}

// response send otp
type ResendOTPResponse struct {
	Message string `json:"message" example:"OTP resent successfully"`
}


