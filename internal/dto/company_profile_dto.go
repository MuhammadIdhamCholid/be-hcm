package dto

import (
	"time"

	"github.com/google/uuid"
)

type CompanyError struct {
	Error  string `json:"error" example:"error"`
	Detail string `json:"detail" example:"detail error"`
}

type CompanyShiftRequest struct {
	Name      string `json:"name" example:"Shift 1"`
	StartTime string `json:"startTime" example:"08:00"` // pakai string format HH:mm
	EndTime   string `json:"endTime" example:"17:00"`
}

type CompanyShiftResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	StartTime string    `json:"startTime"` // di-serialize ke format "15:04"
	EndTime   string    `json:"endTime"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UpdateCompanyProfileRequest struct {
	Name              *string   `json:"name,omitempty"`
	PhoneNumber       *string   `json:"phoneNumber,omitempty"`
	EmailAddress      *string   `json:"emailAddress,omitempty"`
	Website           *string   `json:"website,omitempty"`
	NPWP              *string   `json:"npwp,omitempty"`
	BusinessPermit    *string   `json:"businessPermit,omitempty"`
	Industry          *string   `json:"industry,omitempty"`
	BusinessCategory  *string   `json:"businessCategory,omitempty"`
	FoundedYear       *int      `json:"foundedYear,omitempty"`
	BusinessType      *string   `json:"businessType,omitempty"`
	EmployeeCount     *int      `json:"employeeCount,omitempty"`
	AnnualRevenue     *float64  `json:"annualRevenue,omitempty"`
	PrimaryContact    *string   `json:"primaryContact,omitempty"`
	SocialMedia       *[]string `json:"socialMedia,omitempty"`
	CustomerStatus    *string   `json:"customerStatus,omitempty"`
	CommunicationPref *string   `json:"communicationPreference,omitempty"`
	Keywords          *string   `json:"keywords,omitempty"`
	RegionCode        *string   `json:"regionCode,omitempty"`
	DataSource        *string   `json:"dataSource,omitempty"`
	DataOwner         *string   `json:"dataOwner,omitempty"`
	Notes             *string   `json:"notes,omitempty"`
	IsActive          *bool     `json:"isActive,omitempty"`

	Picture *string `json:"picture,omitempty"`

	Shifts *[]CompanyShiftRequest `json:"shifts,omitempty"`
}

type UpdateCompanyLocationRequest struct {
	Address         string   `json:"address" example:"Jl. Sudirman No. 10, Jakarta"`
	OfficeLatitude  *float64 `json:"officeLatitude,omitempty" example:"-6.200000"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty" example:"106.816666"`
	RadiusMeters    int      `json:"radiusMeters" example:"100"`
}

type UpdateCompanyLocationResponse struct {
	CompanyID       uuid.UUID `json:"companyId"`
	Address         string    `json:"address"`
	OfficeLatitude  float64   `json:"officeLatitude"`
	OfficeLongitude float64   `json:"officeLongitude"`
	RadiusMeters    int       `json:"radiusMeters"`
}

type CompanyLocationResponse struct {
	OfficeLatitude  *float64 `json:"officeLatitude"`
	OfficeLongitude *float64 `json:"officeLongitude"`
	RadiusMeters    int      `json:"radiusMeters"`
}

type CompanyProfileResponse struct {
	ID                uuid.UUID              `json:"id"`
	Name              string                 `json:"name"`
	NPWP              *string                `json:"npwp"`
	PhoneNumber       string                 `json:"phoneNumber"`
	EmailAddress      *string                `json:"emailAddress"`
	Website           *string                `json:"website"`
	Address           string                 `json:"address"`
	Industry          *string                `json:"industry"`
	BusinessCategory  *string                `json:"businessCategory"`
	BusinessPermit    *string                `json:"businessPermit"`
	BusinessType      *string                `json:"businessType"`
	FoundedYear       *int                   `json:"foundedYear"`
	EmployeeCount     *int                   `json:"employeeCount"`
	AnnualRevenue     *float64               `json:"annualRevenue"`
	PrimaryContact    *string                `json:"primaryContact"`
	SocialMedia       []string               `json:"socialMedia"`
	CustomerStatus    *string                `json:"customerStatus"`
	CommunicationPref *string                `json:"communicationPreference"`
	Keywords          *string                `json:"keywords"`
	RegionCode        *string                `json:"regionCode"`
	DataSource        *string                `json:"dataSource"`
	DataOwner         *string                `json:"dataOwner"`
	Notes             *string                `json:"notes"`
	IsActive          bool                   `json:"isActive"`

	OfficeLatitude  *float64 `json:"officeLatitude"`
	OfficeLongitude *float64 `json:"officeLongitude"`
	RadiusMeters    int      `json:"radiusMeters"`
	Picture         *string  `json:"picture"`

	Shifts []CompanyShiftResponse `json:"shifts"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
