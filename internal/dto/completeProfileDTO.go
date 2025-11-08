package dto

//
// ────────────────────────────────────────────────
//   COMPLETE PROFILE REQUEST
// ────────────────────────────────────────────────
//

type CompleteProfileRequest struct {
	Name        string `json:"name" binding:"required" example:"Jono"`
	PhoneNumber string `json:"phoneNumber" binding:"required" example:"081234567890"`
	CompanyName string `json:"companyName" binding:"required" example:"PT. ABC"`
}

//
// ────────────────────────────────────────────────
//   COMPLETE PROFILE DTO
// ────────────────────────────────────────────────
//

type CompleteProfileResponse struct {
	Message     string                 `json:"message" example:"success"`
	AccessToken string                 `json:"accessToken" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Data        CompleteProfilePayload `json:"data"`
}

type CompleteProfilePayload struct {
	UserID           string `json:"userId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	EmployeeID       string `json:"employeeId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	CompanyProfileID string `json:"companyProfileId" example:"1dsdajsnfaksjdkasd-asdkajnd1skdfakdjnf"`
	Name             string `json:"name" example:"Jono"`
	Email            string `json:"email" example:"jono@example.com"`
	PhoneNumber      string `json:"phoneNumber" example:"081234567890"`
	CompanyName      string `json:"companyName" example:"PT. ABC"`
	Role             string `json:"role" example:"admin"`
	NeedsProfile     bool   `json:"needsProfile" example:"false"`
	EmployeeCount    int    `json:"employeeCount" example:"10"`
	IsActive         bool   `json:"isActive" example:"true"`
	TrialEnd         string `json:"trialEnd" example:"2023-01-01"`
}
