package dto

type CompleteProfileError struct {
	Error  string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail error"`
}

type CompleteProfileRequest struct {
	Name        string `json:"name" binding:"required" example:"Jono"`
	PhoneNumber string `json:"phoneNumber" binding:"required" example:"081234567890"`
	CompanyName string `json:"companyName" binding:"required" example:"PT. ABC"`
}

type CompleteProfileResponse struct {
	Message     string                 `json:"message" example:"success"`
	AccessToken string                 `json:"accessToken" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Data        CompleteProfilePayload `json:"data"`
}

type CompleteProfilePayload struct {
	UserID       string `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name         string `json:"name" example:"Jono"`
	Email        string `json:"email" example:"jono@example.com"`
	PhoneNumber  string `json:"phoneNumber" example:"081234567890"`
	CompanyName  string `json:"companyName" example:"PT. ABC"`
	Role         string `json:"role" example:"admin"`
	NeedsProfile bool   `json:"needsProfile" example:"false"`
}
