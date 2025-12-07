package dto

type AttendanceRequest struct {
	EmployeeID string `json:"employeeId" binding:"required"`
	ShiftID    string `json:"shiftId" binding:"required"`

	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	NetworkIP *string  `json:"networkIp,omitempty"`
}

type AttendancePayload struct {
	ID               string `json:"id"`
	EmployeeID       string `json:"employeeId"`
	ShiftID          string `json:"shiftId"`
	CompanyProfileID string `json:"companyProfileId"`
	AttendanceRuleID string `json:"attendanceRuleId"`

	EmployeeName string `json:"employeeName"`
	Date         string `json:"date"`
	CheckInTime  string `json:"checkInTime,omitempty"`
	CheckOutTime string `json:"checkOutTime,omitempty"`
	Status       string `json:"status"`

	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	NetworkIP *string  `json:"networkIp,omitempty"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type DataAttendance struct {
	Count int                 `json:"count"`
	Data  []AttendancePayload `json:"data"`
}

type AttendanceDownloadRequest struct {
	Month  *int   `form:"month" json:"month"`
	Format string `form:"format" json:"format" binding:"required,oneof=pdf csv"`
}
