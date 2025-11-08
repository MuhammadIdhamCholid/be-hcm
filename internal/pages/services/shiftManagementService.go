package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"humadify/internal/dto"
	"humadify/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShiftServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error
	
	CreateShift(userID, employeeID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftPayload, error)
	UpdateShift(userID, employeeID, companyProfileID, shiftID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftPayload, error)
	DeleteShift(userID, employeeID, companyProfileID, shiftID uuid.UUID, ipAddress string) error

	DataShift(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataShift, error)
	DetailShift(ctx context.Context, companyProfileID, shiftID uuid.UUID) (*dto.ShiftPayload, error)
}

type ShiftService struct {
	DB *gorm.DB
}

func NewShiftService(db *gorm.DB) ShiftServiceInterface {
	return &ShiftService{
		DB: db,
	}
}

func (s *ShiftService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: &companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *ShiftService) CreateShift(userID, employeeID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftPayload, error) {
	if req.ShiftName == "" {
		return nil, fmt.Errorf("shift name is required")
	}
	if req.StartTime == "" || req.EndTime == "" {
		return nil, fmt.Errorf("start time and end time are required")
	}
	if len(req.DayOfWeek) == 0 {
		return nil, fmt.Errorf("dayOfWeek cannot be empty")
	}

	for _, day := range req.DayOfWeek {
		if day < 0 || day > 6 {
			return nil, fmt.Errorf("invalid dayOfWeek value: %d (must be between 0 and 6)", day)
		}
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	var resp *dto.ShiftPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.Shift
		if err := tx.
			Where("shift_name = ? AND company_profile_id = ?", req.ShiftName, companyProfileID).
			First(&existing).Error; err == nil {
			return fmt.Errorf("shift with name '%s' already exists", req.ShiftName)
		} else if err != gorm.ErrRecordNotFound {
			return fmt.Errorf("failed to check existing shift: %w", err)
		}

		allowedNetworksJSON, err := json.Marshal(req.AllowedNetworks)
		if err != nil {
			return fmt.Errorf("failed to encode allowed networks: %w", err)
		}
		dayOfWeekJSON, err := json.Marshal(req.DayOfWeek)
		if err != nil {
			return fmt.Errorf("failed to encode dayOfWeek: %w", err)
		}

		shift := models.Shift{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			ShiftName:        req.ShiftName,
			StartTime:        req.StartTime,
			EndTime:          req.EndTime,
			IsNightShift:     req.IsNightShift,
			OfficeLatitude:   req.OfficeLatitude,
			OfficeLongitude:  req.OfficeLongitude,
			RadiusMeters:     req.RadiusMeters,
			AllowedNetworks:  allowedNetworksJSON,
			MaxLateMinutes:   req.MaxLateMinutes,
			DayOfWeek:        dayOfWeekJSON,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		if err := tx.Create(&shift).Error; err != nil {
			return fmt.Errorf("failed to create shift: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, fmt.Sprintf("create shift %s", shift.ShiftName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var allowedNetworks []string
		_ = json.Unmarshal(shift.AllowedNetworks, &allowedNetworks)

		var days []int
		_ = json.Unmarshal(shift.DayOfWeek, &days)

		dayNames := map[int]string{
			0: "Sunday",
			1: "Monday",
			2: "Tuesday",
			3: "Wednesday",
			4: "Thursday",
			5: "Friday",
			6: "Saturday",
		}
		var dayOfWeekNames []string
		for _, d := range days {
			if name, ok := dayNames[d]; ok {
				dayOfWeekNames = append(dayOfWeekNames, name)
			} else {
				dayOfWeekNames = append(dayOfWeekNames, fmt.Sprintf("Unknown(%d)", d))
			}
		}

		resp = &dto.ShiftPayload{
				ID:              shift.ID.String(),
				ShiftName:       shift.ShiftName,
				StartTime:       shift.StartTime,
				EndTime:         shift.EndTime,
				IsNightShift:    shift.IsNightShift,
				OfficeLatitude:  shift.OfficeLatitude,
				OfficeLongitude: shift.OfficeLongitude,
				RadiusMeters:    shift.RadiusMeters,
				AllowedNetworks: allowedNetworks,
				MaxLateMinutes:  shift.MaxLateMinutes,
				DayOfWeek:       dayOfWeekNames,
			}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *ShiftService) UpdateShift(userID, employeeID, companyProfileID, shiftID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftPayload, error) {
	if req.ShiftName == "" {
		return nil, fmt.Errorf("shift name is required")
	}
	if req.StartTime == "" || req.EndTime == "" {
		return nil, fmt.Errorf("start time and end time are required")
	}
	if len(req.DayOfWeek) == 0 {
		return nil, fmt.Errorf("dayOfWeek cannot be empty")
	}

	for _, day := range req.DayOfWeek {
		if day < 0 || day > 6 {
			return nil, fmt.Errorf("invalid dayOfWeek value: %d (must be between 0 and 6)", day)
		}
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)

	var updatedShift dto.ShiftPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var shift models.Shift

		if err := tx.
			Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {
			return fmt.Errorf("shift not found")
		}

		var existing models.Shift
		if err := tx.
			Where("shift_name = ? AND company_profile_id = ? AND id <> ?", req.ShiftName, companyProfileID, shiftID).
			First(&existing).Error; err == nil {
			return fmt.Errorf("another shift with name '%s' already exists", req.ShiftName)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check shift name: %w", err)
		}

		allowedNetworksJSON, err := json.Marshal(req.AllowedNetworks)
		if err != nil {
			return fmt.Errorf("failed to encode allowed networks: %w", err)
		}
		dayOfWeekJSON, err := json.Marshal(req.DayOfWeek)
		if err != nil {
			return fmt.Errorf("failed to encode dayOfWeek: %w", err)
		}

		shift.ShiftName = req.ShiftName
		shift.StartTime = req.StartTime
		shift.EndTime = req.EndTime
		shift.OfficeLatitude = req.OfficeLatitude
		shift.OfficeLongitude = req.OfficeLongitude
		shift.RadiusMeters = req.RadiusMeters
		shift.AllowedNetworks = allowedNetworksJSON
		shift.MaxLateMinutes = req.MaxLateMinutes
		shift.IsNightShift = req.IsNightShift
		shift.DayOfWeek = dayOfWeekJSON
		shift.UpdatedAt = now

		if err := tx.Save(&shift).Error; err != nil {
			return fmt.Errorf("failed to update shift: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, fmt.Sprintf("update shift %s", shift.ShiftName), ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var allowed []string
		_ = json.Unmarshal(shift.AllowedNetworks, &allowed)
		var days []int
		_ = json.Unmarshal(shift.DayOfWeek, &days)

		dayNames := map[int]string{
			0: "Sunday",
			1: "Monday",
			2: "Tuesday",
			3: "Wednesday",
			4: "Thursday",
			5: "Friday",
			6: "Saturday",
		}
		var dayOfWeekNames []string
		for _, d := range days {
			if name, ok := dayNames[d]; ok {
				dayOfWeekNames = append(dayOfWeekNames, name)
			} else {
				dayOfWeekNames = append(dayOfWeekNames, fmt.Sprintf("Unknown(%d)", d))
			}
		}

		updatedShift = dto.ShiftPayload{
			ID:              shift.ID.String(),
			ShiftName:       shift.ShiftName,
			StartTime:       shift.StartTime,
			EndTime:         shift.EndTime,
			OfficeLatitude:  shift.OfficeLatitude,
			OfficeLongitude: shift.OfficeLongitude,
			RadiusMeters:    shift.RadiusMeters,
			AllowedNetworks: allowed,
			MaxLateMinutes:  shift.MaxLateMinutes,
			IsNightShift:    shift.IsNightShift,
			DayOfWeek:       dayOfWeekNames,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &updatedShift, nil
}

func (s *ShiftService) DeleteShift(userID, employeeID, companyProfileID, shiftID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).First(&shift).Error; err != nil {
			return fmt.Errorf("shift not found")
		}

		if err := tx.Where("shift_id = ?", shift.ID).Delete(&models.EmployeeShift{}).Error; err != nil {
			return fmt.Errorf("failed to delete related employee shifts: %w", err)
		}

		if err := tx.Delete(&shift).Error; err != nil {
			return fmt.Errorf("failed to delete shift: %w", err)
		}

		if err := s.LogAction(tx, userID, companyProfileID, fmt.Sprintf("delete shift %s", shift.ShiftName), ipAddress); err != nil {
			return err
		}

		return nil
	})
}

func (s *ShiftService) DataShift(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataShift, error) {
	var shifts []models.Shift

	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Find(&shifts).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch shifts: %w", err)
	}

	if len(shifts) == 0 {
		return &dto.DataShift{
			Count: 0,
			Data:  []dto.ShiftPayload{},
		}, nil
	}

	dayNames := map[int]string{
		0: "Sunday",
		1: "Monday",
		2: "Tuesday",
		3: "Wednesday",
		4: "Thursday",
		5: "Friday",
		6: "Saturday",
	}

	shiftPayloads := make([]dto.ShiftPayload, 0, len(shifts))
	for _, shift := range shifts {
		var allowedNetworks []string
		var days []int

		_ = json.Unmarshal(shift.AllowedNetworks, &allowedNetworks)
		_ = json.Unmarshal(shift.DayOfWeek, &days)

		isNightShift := shift.IsNightShift
		if !isNightShift {
			if t, err := time.Parse("15:04", shift.StartTime); err == nil && t.Hour() >= 23 {
				isNightShift = true
			}
		}

		var dayOfWeekNames []string
		for _, d := range days {
			if name, ok := dayNames[d]; ok {
				dayOfWeekNames = append(dayOfWeekNames, name)
			}
		}

		shiftPayloads = append(shiftPayloads, dto.ShiftPayload{
			ID:              shift.ID.String(),
			ShiftName:       shift.ShiftName,
			StartTime:       shift.StartTime,
			EndTime:         shift.EndTime,
			OfficeLatitude:  shift.OfficeLatitude,
			OfficeLongitude: shift.OfficeLongitude,
			RadiusMeters:    shift.RadiusMeters,
			AllowedNetworks: allowedNetworks,
			MaxLateMinutes:  shift.MaxLateMinutes,
			IsNightShift:    isNightShift,
			DayOfWeek:       dayOfWeekNames,
		})
	}

	return &dto.DataShift{
		Count: len(shiftPayloads),
		Data:  shiftPayloads,
	}, nil
}

func (s *ShiftService) DetailShift(ctx context.Context, companyProfileID, shiftID uuid.UUID) (*dto.ShiftPayload, error) {
	var shift models.Shift

	if err := s.DB.
		Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
		First(&shift).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("shift not found")
		}
		return nil, fmt.Errorf("failed to fetch shift: %w", err)
	}

	var allowed []string
	var days []int
	_ = json.Unmarshal(shift.AllowedNetworks, &allowed)
	_ = json.Unmarshal(shift.DayOfWeek, &days)

	isNight := shift.IsNightShift
	if !isNight {
		if t, err := time.Parse("15:04", shift.StartTime); err == nil && t.Hour() >= 23 {
			isNight = true
		}
	}

	dayNames := map[int]string{
		0: "Sunday",
		1: "Monday",
		2: "Tuesday",
		3: "Wednesday",
		4: "Thursday",
		5: "Friday",
		6: "Saturday",
	}
	var dayOfWeekNames []string
	for _, d := range days {
		if name, ok := dayNames[d]; ok {
			dayOfWeekNames = append(dayOfWeekNames, name)
		}
	}

	shiftPayload := dto.ShiftPayload{
		ID:              shift.ID.String(),
		ShiftName:       shift.ShiftName,
		StartTime:       shift.StartTime,
		EndTime:         shift.EndTime,
		OfficeLatitude:  shift.OfficeLatitude,
		OfficeLongitude: shift.OfficeLongitude,
		RadiusMeters:    shift.RadiusMeters,
		AllowedNetworks: allowed,
		MaxLateMinutes:  shift.MaxLateMinutes,
		IsNightShift:    isNight,
		DayOfWeek:       dayOfWeekNames,
	}

	return &shiftPayload, nil
}
