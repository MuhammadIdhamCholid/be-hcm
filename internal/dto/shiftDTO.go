package dto

type ShiftRequest struct {
	ShiftName string `json:"shiftName" binding:"required"`
	StartTime string `json:"startTime" binding:"required"` // format "HH:mm"
	EndTime   string `json:"endTime" binding:"required"`   // format "HH:mm"`

	OfficeLatitude  *float64 `json:"officeLatitude,omitempty"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty"`
	RadiusMeters    int      `json:"radiusMeters"`
	AllowedNetworks []string `json:"allowedNetworks,omitempty"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`

	IsNightShift bool  `json:"isNightShift"`
	DayOfWeek    []int `json:"dayOfWeek" binding:"required"` // [1,2,3,4,5]
}

type ShiftPayload struct {
	ID        string `json:"id"`
	ShiftName string `json:"shiftName"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`

	OfficeLatitude  *float64 `json:"officeLatitude,omitempty"`
	OfficeLongitude *float64 `json:"officeLongitude,omitempty"`
	RadiusMeters    int      `json:"radiusMeters"`
	AllowedNetworks []string `json:"allowedNetworks,omitempty"`
	MaxLateMinutes  int      `json:"maxLateMinutes"`

	IsNightShift bool     `json:"isNightShift"`
	DayOfWeek    []string `json:"dayOfWeek"`
}

type DataShift struct {
	Count int            `json:"count"`
	Data  []ShiftPayload `json:"data"`
}
