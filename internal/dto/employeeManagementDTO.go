package dto

import "mime/multipart"

//
// ────────────────────────────────────────────────
//   EMPLOYEE REQUEST DTO
// ────────────────────────────────────────────────
//

type EmployeeCreateRequest struct {
	IDCardNumber     *string `json:"idCardNumber" binding:"omitempty"`
	Email            string  `json:"email" binding:"required,email"`
	FullName         string  `json:"fullName" binding:"required"`
	Department       string  `json:"department" binding:"required"`
	Role             string  `json:"role" binding:"required"`
	EmploymentStatus string  `json:"employmentStatus" binding:"omitempty"`
	JoinedDate       string  `json:"joinedDate"`
}

type EmployeeUpdateRequest struct {
	Email    string `json:"email,omitempty" binding:"omitempty,email"`
	Password string `json:"password,omitempty"`

	IDCardNumber     string  `json:"idCardNumber,omitempty"`
	FullName         string  `json:"fullName,omitempty"`
	Department       string  `json:"department,omitempty"`
	Role             string  `json:"role,omitempty"`
	EmploymentStatus string  `json:"employmentStatus,omitempty"`
	PKWTTNumber      *string `json:"pkwttNumber,omitempty"`
	JoinedDate       *string `json:"joinedDate,omitempty"`
	Status           string  `json:"status,omitempty"`
	IsVerified       *bool   `json:"isVerified,omitempty"`
}

type AssignShiftRequest struct {
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"` // daftar ID karyawan
	ShiftID     string   `json:"shiftId" binding:"required"`           // ID shift yang akan diassign
}

type ImportEmployeesRequest struct {
	File *multipart.FileHeader `form:"file" binding:"required"`
}


type EmployeePayload struct {
	ID               string            `json:"id"`
	UserID           string            `json:"userId"`
	CompanyProfileID string            `json:"companyProfileId"`
	Email            string            `json:"email"`
	PasswordDefault  string            `json:"passwordDefault,omitempty"`
	IsVerified       bool              `json:"isVerified"`
	IDCardNumber     string            `json:"idCardNumber"`
	FullName         string            `json:"fullName"`
	DepartmentID     string            `json:"departmentId"`
	DepartmentName   string            `json:"departmentName,omitempty"`
	RoleID           string            `json:"roleId"`
	RoleName         string            `json:"roleName,omitempty"`
	EmploymentStatus string            `json:"employmentStatus"`
	PKWTTNumber      string            `json:"pkwttNumber"`
	JoinedDate       string            `json:"joinedDate"`
	Status           string            `json:"status"`
	PhoneNumber      string            `json:"phoneNumber,omitempty"`
	Picture          string            `json:"picture,omitempty"`
	Shifts           *ShiftDataPayload `json:"shifts,omitempty"`
}

type ShiftDataPayload struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

type DataEmployee struct {
	Count int               `json:"count"`
	Data  []EmployeePayload `json:"data"`
}

