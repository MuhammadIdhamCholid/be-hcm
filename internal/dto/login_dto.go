package dto

import "github.com/google/uuid"

type UserPayload struct {
	UserID     uuid.UUID `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name       string    `json:"name" example:"Jono"`
	Email      string    `json:"email" example:"jono@example.com"`
	Role       string    `json:"role" example:"admin"`
	RoleID     string    `json:"roleId,omitempty" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	CompanyID  string    `json:"companyId,omitempty" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	IsVerified bool      `json:"isVerified"`
}

// ==================================

type OAuthLoginError struct {
	Error  string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail"`
}

type OAuthLoginRequest struct {
	IDToken string `json:"idToken" binding:"required" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
}

type OAuthLoginResponse struct {
	IsNew        bool        `json:"isNew"`
	RequiresOTP  bool        `json:"requiresOTP"`
	NeedsProfile bool        `json:"needsProfile"`
	Data         UserPayload `json:"data"`
}

// ==================================

type LoginError struct {
	Error  string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"jono@example.com"`
	Password string `json:"password" binding:"required" example:"password"`
}

type LoginResponse struct {
	IsNew        bool        `json:"isNew"`
	RequiresOTP  bool        `json:"requiresOTP"`
	NeedsProfile bool        `json:"needsProfile"`
	Data         UserPayload `json:"data"`
}

// ==================================

type LogoutResponse struct {
	Message string `json:"message" example:"success"`
}

type LogoutError struct {
	Error  string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail"`
}
