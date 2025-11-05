package services

import (
	"context"
	"errors"
	"fmt"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceServiceInterface interface {
	LogAction(userID, companyID uuid.UUID, action string) error
	CheckIn(ctx context.Context, req dto.CheckInRequest) (*dto.AttendanceDTO, error)
	CheckOut(ctx context.Context, req dto.CheckOutRequest) (*dto.AttendanceDTO, error)
	GetAllAttendances(ctx context.Context, companyID uuid.UUID, userID *uuid.UUID) (*dto.AttendanceResponse, error)
	GetUserAttendances(ctx context.Context, userID uuid.UUID, limit, offset int) (*dto.AttendanceResponse, error)
}

type AttendanceService struct {
	DB *gorm.DB
}

func NewAttendanceService(db *gorm.DB) AttendanceServiceInterface {
	return &AttendanceService{DB: db}
}

func (s *AttendanceService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	var user models.Users
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("cannot log action: user not found")
	}

	logEntry := models.Logs{
		ID:        uuid.New(),
		UserID:    userID,
		CompanyID: companyID,
		Action:    action,
		Timestamp: time.Now().UTC(),
	}

	return s.DB.Create(&logEntry).Error
}

func (s *AttendanceService) CheckIn(ctx context.Context, req dto.CheckInRequest) (*dto.AttendanceDTO, error) {
	var employee models.Employee
	var company models.Company
	var shifts []models.CompanyShift
	var attendance models.Attendance

	now := time.Now()
	if req.Timestamp != nil {
		now = *req.Timestamp
	}
	date := now.Truncate(24 * time.Hour)

	parseShiftTime := func(t string) (int, int, error) {
		parsed, err := time.Parse("15:04", t)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid time format: %s", t)
		}
		return parsed.Hour(), parsed.Minute(), nil
	}

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// === Ambil data employee ===
		if err := tx.Where("user_id = ? AND company_id = ?", req.UserID, req.CompanyID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for this user in the company")
		}
		req.EmployeeID = employee.ID

		if err := tx.First(&company, "id = ?", req.CompanyID).Error; err != nil {
			return fmt.Errorf("company not found")
		}

		if req.Latitude == nil || req.Longitude == nil {
			return errors.New("location is required for check-in")
		}
		if company.OfficeLatitude != nil && company.OfficeLongitude != nil {
			if !utils.IsWithinRadius(*req.Latitude, *req.Longitude, *company.OfficeLatitude, *company.OfficeLongitude, float64(company.RadiusMeters)) {
				return errors.New("check-in location is outside allowed radius")
			}
		}

		if err := tx.Where("employee_id = ? AND company_id = ? AND date = ? AND type = ?", 
			req.EmployeeID, req.CompanyID, date, "checkin").
			First(&models.Attendance{}).Error; err == nil {
			return errors.New("employee already checked in today")
		}

		if err := tx.Where("company_id = ?", req.CompanyID).Find(&shifts).Error; err != nil {
			return fmt.Errorf("failed to load company shifts: %w", err)
		}
		if len(shifts) == 0 {
			return errors.New("no shift configured for this company")
		}

		var selectedShift *models.CompanyShift
		if req.ShiftID != nil {
			for _, sh := range shifts {
				if sh.ID == *req.ShiftID {
					selectedShift = &sh
					break
				}
			}
			if selectedShift == nil {
				return fmt.Errorf("invalid shiftId: not found in company shifts")
			}

			startHour, startMin, _ := parseShiftTime(selectedShift.StartTime)
			endHour, endMin, _ := parseShiftTime(selectedShift.EndTime)

			shiftStart := time.Date(now.Year(), now.Month(), now.Day(), startHour, startMin, 0, 0, now.Location())
			shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, now.Location())
			if shiftEnd.Before(shiftStart) {
				shiftEnd = shiftEnd.Add(24 * time.Hour)
			}

			if now.Before(shiftStart.Add(-30*time.Minute)) || now.After(shiftEnd.Add(6*time.Hour)) {
				return errors.New("check-in time not valid for selected shift")
			}
		} else {
			for _, sh := range shifts {
				startHour, startMin, _ := parseShiftTime(sh.StartTime)
				endHour, endMin, _ := parseShiftTime(sh.EndTime)

				shiftStart := time.Date(now.Year(), now.Month(), now.Day(), startHour, startMin, 0, 0, now.Location())
				shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, now.Location())

				if shiftEnd.Before(shiftStart) {
					shiftEnd = shiftEnd.Add(24 * time.Hour)
				}

				if now.After(shiftStart.Add(-30*time.Minute)) && now.Before(shiftEnd.Add(6*time.Hour)) {
					selectedShift = &sh
					break
				}
			}
			if selectedShift == nil {
				return errors.New("no active shift found for current time")
			}
		}

		startHour, startMin, _ := parseShiftTime(selectedShift.StartTime)
		shiftStart := time.Date(now.Year(), now.Month(), now.Day(), startHour, startMin, 0, 0, now.Location())

		status := "present"
		notes := "tepat waktu"
		if now.After(shiftStart) {
			diffMinutes := int(now.Sub(shiftStart).Minutes())
			if diffMinutes >= 30 {
				status = "late"
			}
			notes = fmt.Sprintf("terlambat %d menit", diffMinutes)
		}
		if req.Notes != "" {
			notes = req.Notes
		}

		attendance = models.Attendance{
			ID:         uuid.New(),
			EmployeeID: req.EmployeeID,
			CompanyID:  req.CompanyID,
			ShiftID:    &selectedShift.ID,
			ShiftName:  &selectedShift.Name,
			Date:       date,
			Type:       "checkin",
			Status:     status,
			Notes:      notes,
			Latitude:   req.Latitude,
			Longitude:  req.Longitude,
		}

		if err := tx.Create(&attendance).Error; err != nil {
			return err
		}

		logMsg := fmt.Sprintf("employee %s checked-in at %s (shift: %s, status: %s)", employee.Name, now.Format(time.RFC3339), selectedShift.Name, status)
		return s.LogAction(req.UserID, req.CompanyID, logMsg)
	})

	if err != nil {
		return nil, err
	}
	return mapToAttendanceDTO(&attendance), nil
}


func (s *AttendanceService) CheckOut(ctx context.Context, req dto.CheckOutRequest) (*dto.AttendanceDTO, error) {
	var employee models.Employee
	var company models.Company
	var attendance models.Attendance
	var shift models.CompanyShift

	now := time.Now()
	if req.Timestamp != nil {
		now = *req.Timestamp
	}
	date := now.Truncate(24 * time.Hour)

	parseHourMinute := func(t string) (int, int, error) {
		parsed, err := time.Parse("15:04", t)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid time format: %s", t)
		}
		return parsed.Hour(), parsed.Minute(), nil
	}

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND company_id = ?", req.UserID, req.CompanyID).
			First(&employee).Error; err != nil {
			return fmt.Errorf("employee not found for this user in the company")
		}
		req.EmployeeID = employee.ID

		if err := tx.First(&company, "id = ?", req.CompanyID).Error; err != nil {
			return fmt.Errorf("company not found")
		}

		if req.Latitude == nil || req.Longitude == nil {
			return errors.New("location is required for check-out")
		}
		if company.OfficeLatitude != nil && company.OfficeLongitude != nil {
			if !utils.IsWithinRadius(*req.Latitude, *req.Longitude, *company.OfficeLatitude, *company.OfficeLongitude, float64(company.RadiusMeters)) {
				return errors.New("check-out location is outside allowed radius")
			}
		}

		if err := tx.Where("employee_id = ? AND company_id = ? AND date = ? AND type = ?", req.EmployeeID, req.CompanyID, date, "checkout").
			First(&models.Attendance{}).Error; err == nil {
			return errors.New("employee already checked out today")
		}

		if req.ShiftID != nil {
			if err := tx.Where("id = ? AND company_id = ?", *req.ShiftID, req.CompanyID).
				First(&shift).Error; err != nil {
				return errors.New("invalid shiftId or not belongs to this company")
			}

			endHour, endMin, _ := parseHourMinute(shift.EndTime)
			shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, now.Location())
			if shiftEnd.Before(now.Add(-12 * time.Hour)) {
				shiftEnd = shiftEnd.Add(24 * time.Hour)
			}
			if now.Before(shiftEnd.Add(-6 * time.Hour)) {
				return errors.New("check-out time is too early for selected shift")
			}
		} else {
			var checkin models.Attendance
			if err := tx.Where("employee_id = ? AND company_id = ? AND date = ? AND type = ?", req.EmployeeID, req.CompanyID, date, "checkin").
				First(&checkin).Error; err != nil {
				return errors.New("no check-in record found for today")
			}
			if checkin.ShiftID != nil {
				if err := tx.Where("id = ? AND company_id = ?", *checkin.ShiftID, req.CompanyID).
					First(&shift).Error; err != nil {
					return fmt.Errorf("failed to load assigned shift: %w", err)
				}
			} else {
				return errors.New("no shift linked with today's check-in")
			}
		}

		endHour, endMin, err := parseHourMinute(shift.EndTime)
		if err != nil {
			return err
		}
		shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, now.Location())
		if shiftEnd.Before(now.Add(-12 * time.Hour)) {
			shiftEnd = shiftEnd.Add(24 * time.Hour)
		}

		status := "present"
		notes := "pulang tepat waktu"

		if now.Before(shiftEnd) {
			status = "early_leave"
			notes = "pulang lebih awal"
		} else if now.After(shiftEnd.Add(1 * time.Hour)) {
			status = "overtime"
			notes = "lembur"
		}

		if req.Notes != "" {
			notes = req.Notes
		}

		attendance = models.Attendance{
			ID:         uuid.New(),
			EmployeeID: req.EmployeeID,
			CompanyID:  req.CompanyID,
			ShiftID:    &shift.ID,
			ShiftName:  &shift.Name,
			Date:       date,
			Type:       "checkout",
			Status:     status,
			Notes:      notes,
			Latitude:   req.Latitude,
			Longitude:  req.Longitude,
		}

		if err := tx.Create(&attendance).Error; err != nil {
			return err
		}

		logMsg := fmt.Sprintf("employee %s checked-out at %s (shift: %s, status: %s)", employee.Name, now.Format(time.RFC3339), shift.Name, status)
		return s.LogAction(req.UserID, req.CompanyID, logMsg)
	})

	if err != nil {
		return nil, err
	}
	return mapToAttendanceDTO(&attendance), nil
}


// func (s *AttendanceService) UpdateStatus(ctx context.Context, req dto.AttendanceStatusUpdateRequest) (*dto.AttendanceDTO, error) {
// 	var attendance models.Attendance
// 	var employee models.Employee

// 	date := req.Date.Truncate(24 * time.Hour)

// 	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
// 		// resolve employee
// 		if err := tx.Where("user_id = ? AND company_id = ?", req.UserID, req.CompanyID).
// 			First(&employee).Error; err != nil {
// 			return fmt.Errorf("employee not found for user %s in company %s", req.UserID, req.CompanyID)
// 		}
// 		req.EmployeeID = employee.ID

// 		// cari / buat attendance
// 		if err := tx.Where("employee_id = ? AND date = ?", req.EmployeeID, date).
// 			First(&attendance).Error; err != nil {
// 			if errors.Is(err, gorm.ErrRecordNotFound) {
// 				attendance = models.Attendance{
// 					ID:         uuid.New(),
// 					EmployeeID: req.EmployeeID,
// 					CompanyID:  req.CompanyID,
// 					Date:       date,
// 					Status:     req.Status,
// 					Notes:      req.Notes,
// 				}
// 				if err := tx.Create(&attendance).Error; err != nil {
// 					return err
// 				}
// 			} else {
// 				return err
// 			}
// 		} else {
// 			attendance.Status = req.Status
// 			attendance.Notes = req.Notes
// 			if err := tx.Save(&attendance).Error; err != nil {
// 				return err
// 			}
// 		}

// 		// logging
// 		logMsg := fmt.Sprintf("employee %s status updated to '%s' (%s)", employee.Name, req.Status, date.Format("2006-01-02"))
// 		if err := s.LogAction(req.UserID, req.CompanyID, logMsg); err != nil {
// 			return fmt.Errorf("failed to log action: %w", err)
// 		}

// 		return nil
// 	})
// 	if err != nil {
// 		return nil, err
// 	}

// 	return mapToAttendanceDTO(&attendance), nil
// }

func (s *AttendanceService) GetAllAttendances(ctx context.Context, companyID uuid.UUID, userID *uuid.UUID) (*dto.AttendanceResponse, error) {
	var attendances []models.Attendance

	query := s.DB.WithContext(ctx).
		Model(&models.Attendance{}).
		Where("company_id = ?", companyID)

	if userID != nil {
		var employee models.Employee
		if err := s.DB.WithContext(ctx).
			Where("user_id = ? AND company_id = ?", *userID, companyID).
			First(&employee).Error; err != nil {
			return nil, fmt.Errorf("employee not found for user %s in company %s", userID.String(), companyID.String())
		}
		query = query.Where("employee_id = ?", employee.ID)
	}

	if err := query.Order("date DESC, type ASC").Find(&attendances).Error; err != nil {
		return nil, err
	}

	response := dto.AttendanceResponse{
		Total:       len(attendances),
		Attendances: make([]dto.AttendanceDTO, 0, len(attendances)),
	}
	for _, a := range attendances {
		response.Attendances = append(response.Attendances, *mapToAttendanceDTO(&a))
	}

	return &response, nil
}

func (s *AttendanceService) GetUserAttendances(ctx context.Context, userID uuid.UUID, limit, offset int) (*dto.AttendanceResponse, error) {
	var attendances []models.Attendance
	var total int64

	if limit <= 0 {
		limit = 20
	}

	var employee models.Employee
	if err := s.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&employee).Error; err != nil {
		return nil, fmt.Errorf("employee not found for user %s", userID.String())
	}

	query := s.DB.WithContext(ctx).
		Model(&models.Attendance{}).
		Where("employee_id = ?", employee.ID)

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(limit).
		Offset(offset).
		Order("date DESC, type ASC").
		Find(&attendances).Error; err != nil {
		return nil, err
	}

	response := dto.AttendanceResponse{
		Total:       int(total),
		Attendances: make([]dto.AttendanceDTO, 0, len(attendances)),
	}

	for _, a := range attendances {
		response.Attendances = append(response.Attendances, *mapToAttendanceDTO(&a))
	}

	return &response, nil
}

func mapToAttendanceDTO(a *models.Attendance) *dto.AttendanceDTO {
	return &dto.AttendanceDTO{
		ID:         a.ID,
		EmployeeID: a.EmployeeID,
		CompanyID:  a.CompanyID,
		ShiftID:    a.ShiftID,
		ShiftName:  a.ShiftName,
		Date:       a.Date,
		Type:       a.Type,
		Status:     a.Status,
		Notes:      a.Notes,
		Latitude:   a.Latitude,
		Longitude:  a.Longitude,
		CreatedAt:  a.CreatedAt,
		UpdatedAt:  a.UpdatedAt,
	}
}
