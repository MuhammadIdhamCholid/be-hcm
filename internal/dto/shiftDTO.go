package dto

// attendance rule
type AttendanceRuleRequest struct {
	OfficeLatitude  *float64 `json:"officeLatitude,omitempty"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty"`
	RadiusMeters    int      `json:"radiusMeters"`
	AllowedNetworks []string `json:"allowedNetworks,omitempty"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`
}

type AttendanceRuleInfo struct {
	ID              string   `json:"id"`
	OfficeLatitude  *float64 `json:"officeLatitude"`
	OfficeLongitude *float64 `json:"officeLongitude"`

	RadiusMeters    int      `json:"radiusMeters"`
	AllowedNetworks []string `json:"allowedNetworks"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// shift
type ShiftRequest struct {
	AttendanceRuleID string    `json:"attendanceRuleId" validate:"required"`
	ShiftName        string    `json:"shiftName" binding:"required"`
	StartTime        string `json:"startTime" binding:"required"` // format "HH:mm"
	EndTime          string `json:"endTime" binding:"required"`   // format "HH:mm"`
	IsNightShift     bool      `json:"isNightShift"`
	DayOfWeek        []int     `json:"dayOfWeek" binding:"required"` 
}

type ShiftInfo struct {
	ID string `json:"id"`

	ShiftName    string `json:"shiftName"`
	ShiftTime    string `json:"shiftTime"` // format "HH:mm - HH:mm"
	TotalTime 	string `json:"totalTime"`
	IsNightShift bool   `json:"isNightShift"`

	DayOfWeek []int `json:"dayOfWeek"`

	AttendanceRule AttendanceRuleInfo `json:"attendanceRule"`
	Assignments    []EmployeeInfo     `json:"assignments,omitempty"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type DataShift struct {
	Count int         `json:"count"`
	Data  []ShiftInfo `json:"data"`
}

// Assign Shift to employee
type AssignShiftRequest struct {
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"`
	ShiftID     string   `json:"shiftId" binding:"required"`
}

type RemoveEmployeesFromShiftRequest struct {
	EmployeeIDs []string `json:"employeeIDs" binding:"required,min=1"`
}

type EmployeeInfo struct {
	Picture  string `json:"picture"`
	FullName string `json:"fullName"`
}
