package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShiftServiceInterface interface {
	CreateAttendanceRule(userID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error)
	GetAttendanceRule(companyProfileID uuid.UUID) (*dto.AttendanceRuleInfo, error)
	DeleteAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string) error
	UpdateAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error)

	CreateShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error)
	// UpdateShift(userID, companyProfileID, shiftID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error)
	DeleteShift(userID, companyProfileID, shiftID uuid.UUID, ipAddress string) error
	DataShift(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataShift, error)
	DetailShift(ctx context.Context, companyProfileID, shiftID uuid.UUID) (*dto.ShiftInfo, error)

	AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.ShiftInfo, error)
	SwitchEmployeeShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.ShiftInfo, error)
	RemoveEmployeesFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, shiftID uuid.UUID, employeeIDs []uuid.UUID, ipAddress string) error
}

type ShiftService struct {
	DB *gorm.DB
}

func NewShiftService(db *gorm.DB) ShiftServiceInterface {
	return &ShiftService{
		DB: db,
	}
}

// Attendance Rule
func (s *ShiftService) GetAttendanceRule(companyProfileID uuid.UUID) (*dto.AttendanceRuleInfo, error) {
	var rule models.AttendanceRule

	err := s.DB.
		Where("company_profile_id = ?", companyProfileID).
		First(&rule).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // company belum punya rule
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch attendance rule: %w", err)
	}

	var networks []string
	_ = json.Unmarshal(rule.AllowedNetworks, &networks)

	return &dto.AttendanceRuleInfo{
		ID:              rule.ID.String(),
		OfficeLatitude:  rule.OfficeLatitude,
		OfficeLongitude: rule.OfficeLongitude,
		RadiusMeters:    rule.RadiusMeters,
		MaxLateMinutes:  rule.MaxLateMinutes,
		AllowedNetworks: networks,
		CreatedAt:       helpers.DateFormat(rule.CreatedAt),
		UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
	}, nil
}

func (s *ShiftService) CreateAttendanceRule(userID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error) {

	var existing models.AttendanceRule
	err := s.DB.
		Where("company_profile_id = ?", companyProfileID).
		First(&existing).Error

	if err == nil {
		return nil, fmt.Errorf("attendance rule already exists for this company")
	}

	var result dto.AttendanceRuleInfo
	now := time.Now()

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		allowedNetworksJSON, jerr := json.Marshal(req.AllowedNetworks)
		if jerr != nil {
			return fmt.Errorf("invalid allowed networks: %w", jerr)
		}

		rule := models.AttendanceRule{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			OfficeLatitude:   req.OfficeLatitude,
			OfficeLongitude:  req.OfficeLongitude,
			RadiusMeters:     req.RadiusMeters,
			AllowedNetworks:  allowedNetworksJSON,
			MaxLateMinutes:   req.MaxLateMinutes,
			CreatedAt:        now,
		}

		if err := tx.Create(&rule).Error; err != nil {
			return fmt.Errorf("failed to create attendance rule: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, "Membuat aturan absen", ipAddress); err != nil {
			return err
		}

		var networks []string
		if len(rule.AllowedNetworks) > 0 {
			_ = json.Unmarshal(rule.AllowedNetworks, &networks)
		}

		result = dto.AttendanceRuleInfo{
			ID:              rule.ID.String(),
			OfficeLatitude:  rule.OfficeLatitude,
			OfficeLongitude: rule.OfficeLongitude,
			RadiusMeters:    rule.RadiusMeters,
			MaxLateMinutes:  rule.MaxLateMinutes,
			AllowedNetworks: networks,
			CreatedAt:       helpers.DateFormat(rule.CreatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *ShiftService) UpdateAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string, req dto.AttendanceRuleRequest) (*dto.AttendanceRuleInfo, error) {

	var rule models.AttendanceRule

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		if err := tx.Where("company_profile_id = ?", companyProfileID).
			First(&rule).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("attendance rule does not exist")
			}
			return err
		}

		allowedNetworksJSON, err := json.Marshal(req.AllowedNetworks)
		if err != nil {
			return fmt.Errorf("invalid allowed networks: %w", err)
		}

		updates := map[string]interface{}{
			"office_latitude":  req.OfficeLatitude,
			"office_longitude": req.OfficeLongitude,
			"radius_meters":    req.RadiusMeters,
			"max_late_minutes": req.MaxLateMinutes,
			"allowed_networks": allowedNetworksJSON,
			"updated_at":       time.Now(),
		}

		if err := tx.Model(&rule).Updates(updates).Error; err != nil {
			return err
		}

		return utils.LogAction(
			tx, userID, companyProfileID,
			"Memperbarui aturan absen", ipAddress,
		)
	})

	if err != nil {
		return nil, err
	}

	var networks []string
	_ = json.Unmarshal(rule.AllowedNetworks, &networks)

	return &dto.AttendanceRuleInfo{
		ID:              rule.ID.String(),
		OfficeLatitude:  rule.OfficeLatitude,
		OfficeLongitude: rule.OfficeLongitude,
		RadiusMeters:    rule.RadiusMeters,
		MaxLateMinutes:  rule.MaxLateMinutes,
		AllowedNetworks: networks,
		CreatedAt:       helpers.DateFormat(rule.CreatedAt),
		UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
	}, nil
}

func (s *ShiftService) DeleteAttendanceRule(userID, attencaneRuleID, companyProfileID uuid.UUID, ipAddress string) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		var rule models.AttendanceRule

		if err := tx.Where("company_profile_id = ?", companyProfileID).
			First(&rule).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("attendance rule does not exist")
			}
			return err
		}

		if err := tx.Delete(&rule).Error; err != nil {
			return err
		}

		return utils.LogAction(
			tx, userID, companyProfileID,
			"Hapus aturan absen", ipAddress,
		)
	})
}

func (s *ShiftService) CreateShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error) {

	// =========================
	// VALIDATION
	// =========================
	if req.AttendanceRuleID == "" {
		return nil, fmt.Errorf("attendanceRuleId is required")
	}
	if req.ShiftName == "" {
		return nil, fmt.Errorf("shiftName is required")
	}

	// Validasi HH:mm
	if !helpers.IsValidHHMM(req.StartTime) {
		return nil, fmt.Errorf("invalid startTime format (expected HH:mm)")
	}
	if !helpers.IsValidHHMM(req.EndTime) {
		return nil, fmt.Errorf("invalid endTime format (expected HH:mm)")
	}

	if len(req.DayOfWeek) == 0 {
		return nil, fmt.Errorf("dayOfWeek cannot be empty")
	}
	for _, day := range req.DayOfWeek {
		if day < 0 || day > 6 {
			return nil, fmt.Errorf("invalid dayOfWeek value: %d", day)
		}
	}

	// Parse string "HH:mm" → time.Time hari ini (untuk menghitung durasi)
	startParsed, _ := helpers.ParseHHMM(req.StartTime)
	endParsed, _ := helpers.ParseHHMM(req.EndTime)

	now := time.Now()
	var response dto.ShiftInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		attendanceRuleUUID, err := uuid.Parse(req.AttendanceRuleID)
		if err != nil {
			return fmt.Errorf("invalid attendanceRuleId")
		}

		var attendanceRule models.AttendanceRule
		if err := tx.Where("id = ? AND company_profile_id = ?", attendanceRuleUUID, companyProfileID).
			First(&attendanceRule).Error; err != nil {
			return fmt.Errorf("attendance rule not found")
		}

		// Cek shift duplikat
		var existing models.Shift
		if err := tx.Where(
			"shift_name = ? AND company_profile_id = ?",
			req.ShiftName, companyProfileID,
		).First(&existing).Error; err == nil {
			return fmt.Errorf("shift '%s' already exists", req.ShiftName)
		}

		dayOfWeekJSON, _ := json.Marshal(req.DayOfWeek)

		// ==========================
		// SIMPAN SHIFT (STRING)
		// ==========================
		shift := models.Shift{
			ID:               uuid.New(),
			CompanyProfileID: companyProfileID,
			ShiftName:        req.ShiftName,
			StartTime:        req.StartTime, // STRING
			EndTime:          req.EndTime,   // STRING
			IsNightShift:     req.IsNightShift,
			DayOfWeek:        dayOfWeekJSON,
			AttendanceRuleID: attendanceRuleUUID,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		if err := tx.Create(&shift).Error; err != nil {
			return err
		}

		// LOG
		if err := utils.LogAction(
			tx, userID, companyProfileID,
			fmt.Sprintf("Buat shift %s", shift.ShiftName),
			ipAddress,
		); err != nil {
			return err
		}

		var days []int
		_ = json.Unmarshal(shift.DayOfWeek, &days)

		var networks []string
		if len(attendanceRule.AllowedNetworks) > 0 {
			_ = json.Unmarshal(attendanceRule.AllowedNetworks, &networks)
		}

		// =================================
		// LOAD ASSIGNMENT
		// =================================
		var assignData []models.EmployeeShift
		employeeInfos := []dto.EmployeeInfo{}

		if err := tx.Preload("Employee").
			Where("shift_id = ? AND is_active = ?", shift.ID, true).
			Find(&assignData).Error; err == nil {

			for _, es := range assignData {
				if es.Employee != nil {

					pictureURL := ""
					if es.Employee.Picture != nil {
						if url, err := utils.GeneratePresignedURL(ctx, *es.Employee.Picture, 15*time.Minute); err == nil {
							pictureURL = url
						}
					}

					employeeInfos = append(employeeInfos, dto.EmployeeInfo{
						Picture:  pictureURL,
						FullName: es.Employee.FullName,
					})
				}
			}
		}

		// ==========================
		// HITUNG DURASI SHIFT
		// ==========================
		duration := endParsed.Sub(startParsed)
		if duration < 0 {
			duration += 24 * time.Hour
		}

		hours := int(duration.Hours())
		minutes := int(duration.Minutes()) % 60

		var totalTime string
		if minutes == 0 {
			totalTime = fmt.Sprintf("%d Jam", hours)
		} else {
			totalTime = fmt.Sprintf("%d Jam %d Menit", hours, minutes)
		}

		// ==========================
		// RESPONSE DTO
		// ==========================
		response = dto.ShiftInfo{
			ID:           shift.ID.String(),
			ShiftName:    shift.ShiftName,
			ShiftTime:    fmt.Sprintf("%s - %s", shift.StartTime, shift.EndTime),
			TotalTime:    totalTime,
			IsNightShift: shift.IsNightShift,
			DayOfWeek:    days,
			AttendanceRule: dto.AttendanceRuleInfo{
				ID:              attendanceRule.ID.String(),
				OfficeLatitude:  attendanceRule.OfficeLatitude,
				OfficeLongitude: attendanceRule.OfficeLongitude,
				RadiusMeters:    attendanceRule.RadiusMeters,
				MaxLateMinutes:  attendanceRule.MaxLateMinutes,
				AllowedNetworks: networks,
				CreatedAt:       helpers.DateFormat(attendanceRule.CreatedAt),
				UpdatedAt:       helpers.DateFormat(attendanceRule.UpdatedAt),
			},
			Assignments: employeeInfos,
			CreatedAt:   helpers.DateFormat(shift.CreatedAt),
			UpdatedAt:   helpers.DateFormat(shift.UpdatedAt),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &response, nil
}

// func (s *ShiftService) UpdateShift(userID, companyProfileID, shiftID uuid.UUID, req dto.ShiftRequest, ipAddress string) (*dto.ShiftInfo, error) {

// 	if req.ShiftName == "" {
// 		return nil, fmt.Errorf("shiftName is required")
// 	}
// 	if req.StartTime.IsZero() || req.EndTime.IsZero() {
// 		return nil, fmt.Errorf("startTime and endTime are required")
// 	}
// 	if len(req.DayOfWeek) == 0 {
// 		return nil, fmt.Errorf("dayOfWeek cannot be empty")
// 	}

// 	startTime := helpers.ToPureTime(req.StartTime)
// 	endTime := helpers.ToPureTime(req.EndTime)

// 	now := time.Now()

// 	var response dto.ShiftInfo

// 	err := s.DB.Transaction(func(tx *gorm.DB) error {

// 		var shift models.Shift
// 		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
// 			First(&shift).Error; err != nil {
// 			return fmt.Errorf("shift not found")
// 		}

// 		attendanceRuleUUID, err := uuid.Parse(req.AttendanceRuleID)
// 		if err != nil {
// 			return fmt.Errorf("invalid attendanceRuleId")
// 		}

// 		var attendanceRule models.AttendanceRule
// 		if err := tx.Where("id = ? AND company_profile_id = ?", attendanceRuleUUID, companyProfileID).
// 			First(&attendanceRule).Error; err != nil {
// 			return fmt.Errorf("attendance rule not found")
// 		}

// 		var existing models.Shift
// 		if err := tx.Where(
// 			"shift_name = ? AND company_profile_id = ? AND id <> ?",
// 			req.ShiftName, companyProfileID, shiftID,
// 		).First(&existing).Error; err == nil {
// 			return fmt.Errorf("another shift with name '%s' already exists", req.ShiftName)
// 		}

// 		dayOfWeekJSON, _ := json.Marshal(req.DayOfWeek)

// 		shift.ShiftName = req.ShiftName
// 		shift.StartTime = startTime
// 		shift.EndTime = endTime
// 		shift.IsNightShift = req.IsNightShift
// 		shift.DayOfWeek = dayOfWeekJSON
// 		shift.AttendanceRuleID = attendanceRuleUUID
// 		shift.UpdatedAt = now

// 		if err := tx.Save(&shift).Error; err != nil {
// 			return err
// 		}

// 		if err := utils.LogAction(tx, userID, companyProfileID,
// 			fmt.Sprintf("Memperbarui shift %s", shift.ShiftName),
// 			ipAddress,
// 		); err != nil {
// 			return err
// 		}

// 		var days []int
// 		_ = json.Unmarshal(shift.DayOfWeek, &days)

// 		response = dto.ShiftInfo{
// 			ID:        shift.ID.String(),
// 			ShiftName: shift.ShiftName,
// 			ShiftTime: fmt.Sprintf(
// 				"%02d:%02d - %02d:%02d",
// 				shift.StartTime.Hour(), shift.StartTime.Minute(),
// 				shift.EndTime.Hour(), shift.EndTime.Minute(),
// 			),
// 			IsNightShift: shift.IsNightShift,
// 			DayOfWeek:    days,
// 			UpdatedAt:    helpers.DateFormat(shift.UpdatedAt),
// 		}

// 		return nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	return &response, nil
// }

func (s *ShiftService) DeleteShift(userID, companyProfileID, shiftID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).First(&shift).Error; err != nil {
			return fmt.Errorf("shift not found")
		}

		// ⚡ Set shift_id menjadi NULL di employee
		if err := tx.Model(&models.Employee{}).
			Where("shift_id = ?", shift.ID).
			Update("shift_id", nil).Error; err != nil {
			return fmt.Errorf("failed to unset shift from employees: %w", err)
		}

		// Hapus EmployeeShift relasi many-to-many
		if err := tx.Where("shift_id = ?", shift.ID).Delete(&models.EmployeeShift{}).Error; err != nil {
			return fmt.Errorf("failed to delete related employee shifts: %w", err)
		}

		// Hapus shift
		if err := tx.Delete(&shift).Error; err != nil {
			return fmt.Errorf("failed to delete shift: %w", err)
		}

		if err := utils.LogAction(tx, userID, companyProfileID, fmt.Sprintf("Menghapus shift %s", shift.ShiftName), ipAddress); err != nil {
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
			Data:  []dto.ShiftInfo{},
		}, nil
	}

	result := make([]dto.ShiftInfo, 0, len(shifts))

	for _, shift := range shifts {

		// =============================
		// Parse DayOfWeek
		// =============================
		days := []int{}
		_ = json.Unmarshal(shift.DayOfWeek, &days)

		// =============================
		// Load attendance rule
		// =============================
		var rule models.AttendanceRule
		if err := s.DB.WithContext(ctx).Where("id = ?", shift.AttendanceRuleID).First(&rule).Error; err != nil {
			return nil, fmt.Errorf("failed to load attendance rule: %w", err)
		}

		networks := []string{}
		if len(rule.AllowedNetworks) > 0 {
			_ = json.Unmarshal(rule.AllowedNetworks, &networks)
		}

		// =============================
		// Load employee assignments
		// =============================
		var assignData []models.EmployeeShift
		employeeInfos := []dto.EmployeeInfo{}

		if err := s.DB.WithContext(ctx).
			Preload("Employee").
			Where("shift_id = ? AND is_active = ?", shift.ID, true).
			Find(&assignData).Error; err != nil {
			log.Printf("[WARN] failed to fetch assigned employees for shift %s: %v", shift.ID, err)
		}

		for _, es := range assignData {
			if es.Employee == nil {
				continue
			}

			picURL := ""
			if es.Employee.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *es.Employee.Picture, 15*time.Minute); err == nil {
					picURL = url
				}
			}

			employeeInfos = append(employeeInfos, dto.EmployeeInfo{
				FullName: es.Employee.FullName,
				Picture:  picURL,
			})
		}

		// =============================
		// PARSE StartTime & EndTime (STRING → TIME)
		// =============================
		startParsed, err1 := helpers.ParseHHMM(shift.StartTime)
		endParsed, err2 := helpers.ParseHHMM(shift.EndTime)

		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("invalid HH:MM format in shift time: %s - %s", shift.StartTime, shift.EndTime)
		}

		// Hitung durasi shift
		totalDuration := endParsed.Sub(startParsed)
		if endParsed.Before(startParsed) {
			totalDuration += 24 * time.Hour
		}

		totalHours := int(totalDuration.Hours())
		totalMinutes := int(totalDuration.Minutes()) % 60

		totalTime := ""
		if totalMinutes == 0 {
			totalTime = fmt.Sprintf("%d Jam", totalHours)
		} else {
			totalTime = fmt.Sprintf("%d Jam %d Menit", totalHours, totalMinutes)
		}

		// =============================
		// Build DTO
		// =============================
		shiftInfo := dto.ShiftInfo{
			ID:           shift.ID.String(),
			ShiftName:    shift.ShiftName,
			ShiftTime:    fmt.Sprintf("%s - %s", shift.StartTime, shift.EndTime),
			TotalTime:    totalTime,
			IsNightShift: shift.IsNightShift,
			DayOfWeek:    days,
			AttendanceRule: dto.AttendanceRuleInfo{
				ID:              rule.ID.String(),
				OfficeLatitude:  rule.OfficeLatitude,
				OfficeLongitude: rule.OfficeLongitude,
				RadiusMeters:    rule.RadiusMeters,
				MaxLateMinutes:  rule.MaxLateMinutes,
				AllowedNetworks: networks,
				CreatedAt:       helpers.DateFormat(rule.CreatedAt),
				UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
			},
			Assignments: employeeInfos,
			CreatedAt:   helpers.DateFormat(shift.CreatedAt),
			UpdatedAt:   helpers.DateFormat(shift.UpdatedAt),
		}

		result = append(result, shiftInfo)
	}

	return &dto.DataShift{
		Count: len(result),
		Data:  result,
	}, nil
}

func (s *ShiftService) DetailShift(ctx context.Context, companyProfileID, shiftID uuid.UUID) (*dto.ShiftInfo, error) {
	// Ambil shift
	var shift models.Shift
	if err := s.DB.WithContext(ctx).
		Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
		First(&shift).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("shift not found")
		}
		return nil, fmt.Errorf("failed to fetch shift: %w", err)
	}

	// Ambil attendance rule
	var rule models.AttendanceRule
	if err := s.DB.WithContext(ctx).
		Where("id = ?", shift.AttendanceRuleID).
		First(&rule).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("attendance rule not found")
		}
		return nil, fmt.Errorf("failed to fetch attendance rule: %w", err)
	}

	// Allowed networks
	allowed := []string{}
	if len(rule.AllowedNetworks) > 0 {
		_ = json.Unmarshal(rule.AllowedNetworks, &allowed)
	}

	// Day of week
	days := []int{}
	if len(shift.DayOfWeek) > 0 {
		_ = json.Unmarshal(shift.DayOfWeek, &days)
	}

	// ============================
	// PARSE start & end (string → time)
	// ============================
	startParsed, err1 := helpers.ParseHHMM(shift.StartTime)
	endParsed, err2 := helpers.ParseHHMM(shift.EndTime)

	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("invalid HH:MM format in shift time: %s - %s",
			shift.StartTime, shift.EndTime)
	}

	// ============================
	// Tentukan night shift
	// ============================
	isNight := shift.IsNightShift
	if !isNight {
		// Contoh rule: start >= 23:00 atau end < start
		if startParsed.Hour() >= 23 || endParsed.Before(startParsed) {
			isNight = true
		}
	}

	// ============================
	// Hitung total durasi
	// ============================
	duration := endParsed.Sub(startParsed)
	if endParsed.Before(startParsed) {
		duration += 24 * time.Hour
	}

	totalHours := int(duration.Hours())
	totalMinutes := int(duration.Minutes()) % 60

	var totalTime string
	if totalMinutes == 0 {
		totalTime = fmt.Sprintf("%d Jam", totalHours)
	} else {
		totalTime = fmt.Sprintf("%d Jam %d Menit", totalHours, totalMinutes)
	}

	// ============================
	// Ambil employee assignment
	// ============================
	var assignData []models.EmployeeShift
	employees := []dto.EmployeeInfo{}

	if err := s.DB.WithContext(ctx).
		Preload("Employee").
		Where("shift_id = ? AND is_active = ?", shift.ID, true).
		Find(&assignData).Error; err == nil {

		for _, es := range assignData {
			if es.Employee == nil {
				continue
			}

			picURL := ""
			if es.Employee.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *es.Employee.Picture, 15*time.Minute); err == nil {
					picURL = url
				}
			}

			employees = append(employees, dto.EmployeeInfo{
				FullName: es.Employee.FullName,
				Picture:  picURL,
			})
		}
	}

	// ============================
	// Build DTO
	// ============================
	shiftInfo := dto.ShiftInfo{
		ID:           shift.ID.String(),
		ShiftName:    shift.ShiftName,
		ShiftTime:    fmt.Sprintf("%s - %s", shift.StartTime, shift.EndTime), // langsung string
		TotalTime:    totalTime,
		IsNightShift: isNight,
		DayOfWeek:    days,
		CreatedAt:    helpers.DateFormat(shift.CreatedAt),
		UpdatedAt:    helpers.DateFormat(shift.UpdatedAt),

		AttendanceRule: dto.AttendanceRuleInfo{
			ID:              rule.ID.String(),
			OfficeLatitude:  rule.OfficeLatitude,
			OfficeLongitude: rule.OfficeLongitude,
			RadiusMeters:    rule.RadiusMeters,
			MaxLateMinutes:  rule.MaxLateMinutes,
			AllowedNetworks: allowed,
			CreatedAt:       helpers.DateFormat(rule.CreatedAt),
			UpdatedAt:       helpers.DateFormat(rule.UpdatedAt),
		},

		Assignments: employees,
	}

	return &shiftInfo, nil
}

func (s *ShiftService) AssignShiftToEmployees(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.ShiftInfo, error) {

	now := time.Now()
	var result dto.ShiftInfo
	result.Assignments = []dto.EmployeeInfo{}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {
		// Parse shift ID
		shiftID, err := uuid.Parse(req.ShiftID)
		if err != nil {
			return fmt.Errorf("invalid shift ID: %w", err)
		}

		// Fetch shift
		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return fmt.Errorf("failed to fetch shift: %w", err)
		}

		// ==============================
		// Parse string HH:MM → time.Time
		// ==============================
		startParsed, err1 := helpers.ParseHHMM(shift.StartTime)
		endParsed, err2 := helpers.ParseHHMM(shift.EndTime)

		if err1 != nil || err2 != nil {
			return fmt.Errorf("invalid shift time format: %s - %s",
				shift.StartTime, shift.EndTime)
		}

		// ==============================
		// Hitung durasi shift
		// ==============================
		duration := endParsed.Sub(startParsed)
		if endParsed.Before(startParsed) {
			duration += 24 * time.Hour
		}

		totalHours := int(duration.Hours())
		totalMinutes := int(duration.Minutes()) % 60

		var totalTime string
		if totalMinutes == 0 {
			totalTime = fmt.Sprintf("%d Jam", totalHours)
		} else {
			totalTime = fmt.Sprintf("%d Jam %d Menit", totalHours, totalMinutes)
		}

		result.ShiftName = shift.ShiftName
		result.TotalTime = totalTime

		// ==============================
		// Parse employee IDs
		// ==============================
		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		// Fetch employees
		var employees []models.Employee
		if err := tx.Preload("Department").
			Where("id IN ? AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {
			return fmt.Errorf("failed to fetch employees: %w", err)
		}
		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		// ==============================
		// Assign shift per employee
		// ==============================
		for _, emp := range employees {
			if emp.DepartmentID == nil {
				return fmt.Errorf("employee %s does not have a department assigned", emp.FullName)
			}

			// Deactivate active shift
			if err := tx.Model(&models.EmployeeShift{}).
				Where("employee_id = ? AND company_profile_id = ? AND is_active = TRUE",
					emp.ID, companyProfileID).
				Updates(map[string]any{
					"is_active":  false,
					"end_date":   now,
					"updated_at": now,
				}).Error; err != nil {
				return fmt.Errorf("failed to deactivate old shift for %s: %w", emp.FullName, err)
			}

			// Create new employee shift
			newShift := models.EmployeeShift{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          shift.ID,
				CompanyProfileID: companyProfileID,
				StartDate:        now,
				IsActive:         true,
				CreatedAt:        now,
			}
			if err := tx.Create(&newShift).Error; err != nil {
				return fmt.Errorf("failed to assign new shift for %s: %w", emp.FullName, err)
			}

			// Update employee.shift_id
			if err := tx.Model(&models.Employee{}).
				Where("id = ?", emp.ID).
				Update("shift_id", shift.ID).Error; err != nil {

				return fmt.Errorf("failed to update employee shift for %s: %w", emp.FullName, err)
			}

			// Picture URL
			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			result.Assignments = append(result.Assignments, dto.EmployeeInfo{
				FullName: emp.FullName,
				Picture:  pictureURL,
			})
		}

		// Log action
		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Assigned shift '%s' to %d employees", shift.ShiftName, len(employees)),
			ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	return &result, nil
}

func (s *ShiftService) SwitchEmployeeShift(ctx context.Context, userID, companyProfileID uuid.UUID, req dto.AssignShiftRequest, ipAddress string) (*dto.ShiftInfo, error) {
	now := time.Now()
	var result dto.ShiftInfo
	result.Assignments = []dto.EmployeeInfo{}

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {
		// Parse Shift ID
		shiftID, err := uuid.Parse(req.ShiftID)
		if err != nil {
			return fmt.Errorf("invalid shift ID: %w", err)
		}

		// Ambil shift target
		var shift models.Shift
		if err := tx.Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return fmt.Errorf("failed to fetch shift: %w", err)
		}

		// Parsing waktu shift & hitung durasi
		startParsed, err1 := helpers.ParseHHMM(shift.StartTime)
		endParsed, err2 := helpers.ParseHHMM(shift.EndTime)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("invalid shift time format: %s - %s", shift.StartTime, shift.EndTime)
		}

		duration := endParsed.Sub(startParsed)
		if endParsed.Before(startParsed) {
			duration += 24 * time.Hour
		}

		totalHours := int(duration.Hours())
		totalMinutes := int(duration.Minutes()) % 60
		if totalMinutes == 0 {
			result.TotalTime = fmt.Sprintf("%d Jam", totalHours)
		} else {
			result.TotalTime = fmt.Sprintf("%d Jam %d Menit", totalHours, totalMinutes)
		}

		result.ShiftName = shift.ShiftName

		// Parse employee IDs
		empIDs := make([]uuid.UUID, 0, len(req.EmployeeIDs))
		for _, idStr := range req.EmployeeIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid employee ID: %s", idStr)
			}
			empIDs = append(empIDs, id)
		}

		// Fetch employees
		var employees []models.Employee
		if err := tx.Preload("Department").
			Where("id IN ? AND company_profile_id = ?", empIDs, companyProfileID).
			Find(&employees).Error; err != nil {
			return fmt.Errorf("failed to fetch employees: %w", err)
		}
		if len(employees) == 0 {
			return fmt.Errorf("no employees found")
		}

		// ==========================
		// Switch shift per employee
		// ==========================
		for _, emp := range employees {
			if emp.DepartmentID == nil {
				return fmt.Errorf("employee %s does not have a department assigned", emp.FullName)
			}

			// Deactivate active shift lama
			if err := tx.Model(&models.EmployeeShift{}).
				Where("employee_id = ? AND company_profile_id = ? AND is_active = TRUE",
					emp.ID, companyProfileID).
				Updates(map[string]any{
					"is_active":  false,
					"end_date":   now,
					"updated_at": now,
				}).Error; err != nil {
				return fmt.Errorf("failed to deactivate old shift for %s: %w", emp.FullName, err)
			}

			// Assign shift baru
			newShift := models.EmployeeShift{
				ID:               uuid.New(),
				EmployeeID:       emp.ID,
				ShiftID:          shift.ID,
				CompanyProfileID: companyProfileID,
				StartDate:        now,
				IsActive:         true,
				CreatedAt:        now,
			}
			if err := tx.Create(&newShift).Error; err != nil {
				return fmt.Errorf("failed to assign new shift for %s: %w", emp.FullName, err)
			}

			// Update field shift_id di tabel employee
			if err := tx.Model(&models.Employee{}).
				Where("id = ?", emp.ID).
				Update("shift_id", shift.ID).Error; err != nil {
				return fmt.Errorf("failed to update employee shift for %s: %w", emp.FullName, err)
			}

			// Generate presigned URL picture
			pictureURL := ""
			if emp.Picture != nil {
				if url, err := utils.GeneratePresignedURL(ctx, *emp.Picture, 15*time.Minute); err == nil {
					pictureURL = url
				}
			}

			result.Assignments = append(result.Assignments, dto.EmployeeInfo{
				FullName: emp.FullName,
				Picture:  pictureURL,
			})
		}

		// Log action
		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Switched %d employees to shift '%s'", len(employees), shift.ShiftName),
			ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return nil, txErr
	}

	return &result, nil
}

func (s *ShiftService) RemoveEmployeesFromShift(ctx context.Context, userID, companyProfileID uuid.UUID, shiftID uuid.UUID, employeeIDs []uuid.UUID, ipAddress string) error {

	now := time.Now()

	txErr := s.DB.Transaction(func(tx *gorm.DB) error {

		var shift models.Shift
		if err := tx.
			Where("id = ? AND company_profile_id = ?", shiftID, companyProfileID).
			First(&shift).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return fmt.Errorf("failed to fetch shift: %w", err)
		}

		var employees []models.Employee
		if err := tx.Where("id IN ? AND company_profile_id = ?", employeeIDs, companyProfileID).
			Find(&employees).Error; err != nil {
			return fmt.Errorf("failed to fetch employees: %w", err)
		}

		if len(employees) == 0 {
			return fmt.Errorf("no employees found to remove from shift")
		}

		for _, emp := range employees {

			if err := tx.Model(&models.EmployeeShift{}).
				Where("employee_id = ? AND shift_id = ? AND company_profile_id = ? AND is_active = TRUE",
					emp.ID, shift.ID, companyProfileID).
				Updates(map[string]any{
					"is_active":  false,
					"end_date":   now,
					"updated_at": now,
				}).Error; err != nil {

				return fmt.Errorf("failed to deactivate shift for employee %s: %w", emp.FullName, err)
			}

			if err := tx.Model(&models.Employee{}).
				Where("id = ?", emp.ID).
				Update("shift_id", nil).Error; err != nil {

				return fmt.Errorf("failed to remove shift for employee %s: %w", emp.FullName, err)
			}
		}

		if err := utils.LogAction(tx, userID, companyProfileID,
			fmt.Sprintf("Removed %d employees from shift '%s'", len(employees), shift.ShiftName),
			ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if txErr != nil {
		return txErr
	}

	return nil
}
