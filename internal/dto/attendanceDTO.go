package dto

type AttendanceRequest struct {
	EmployeeID string   `json:"employeeId" binding:"required"`
	ShiftID    string   `json:"shiftId" binding:"required"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
}

type AttendanceInfo struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employeeId"`
	ShiftID    string `json:"shiftId"`

	ShiftName    string `json:"shiftName"`
	StartTime    string `json:"startTime"`
	EndTime      string `json:"endTime"`
	IDCardNumber string `json:"idCardNumber"`
	EmployeeName string `json:"employeeName"`
	Date         string `json:"date"`
	CheckInTime  string `json:"checkInTime,omitempty"`
	CheckOutTime string `json:"checkOutTime,omitempty"`
	Status       string `json:"status"`

	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type DataAttendance struct {
	Count int              `json:"count"`
	Data  []AttendanceInfo `json:"data"`
}

type AttendanceDownloadRequest struct {
	Month  *int   `form:"month" json:"month"`
	Format string `form:"format" json:"format" binding:"required,oneof=pdf csv"`
}
