package services

import (
	"context"
	"errors"
	"humadify/helpers"
	"humadify/internal/dto"
	"humadify/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceServiceInterface interface {
	CreateAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error)
	GetAttendanceHistory(ctx context.Context, employeeID, companyProfileID uuid.UUID) (*dto.DataAttendance, error)
}

type AttendanceService struct {
	DB           *gorm.DB
	ShiftService *ShiftService
}

func NewAttendanceService(db *gorm.DB, shiftService *ShiftService) AttendanceServiceInterface {
	return &AttendanceService{
		DB:           db,
		ShiftService: shiftService,
	}
}

func (s *AttendanceService) CreateAttendance(userID, employeeID, companyProfileID uuid.UUID, req dto.AttendanceRequest) (*dto.AttendanceInfo, error) {

	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc)
	today := now.Format("2006-01-02")

	var info dto.AttendanceInfo

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var employee models.Employee
		if err := tx.First(
			&employee,
			"id = ? AND company_profile_id = ?",
			employeeID, companyProfileID,
		).Error; err != nil {
			return errors.New("employee tidak ditemukan")
		}

		var empShift models.ShiftAssignment
		if err := tx.
			Preload("Shift").
			Where(`
                employee_id = ?
                AND shift_id = ?
                AND is_active = TRUE
                AND start_date <= ?
                AND (end_date IS NULL OR end_date >= ?)
            `, employeeID, req.ShiftID, now, now).
			First(&empShift).Error; err != nil {
			return errors.New("shift tidak aktif untuk employee ini")
		}

		shift := empShift.Shift

		var rule models.AttendanceRule
		if err := tx.First(&rule, "company_profile_id = ?", companyProfileID).Error; err != nil {
			return errors.New("attendance rule tidak ditemukan")
		}

		var existing models.Attendance
		err := tx.
			Where(`
                employee_id = ?
                AND shift_id = ?
                AND DATE(check_in_time) = ?
            `, employeeID, req.ShiftID, today).
			First(&existing).Error

		// =======================================================
		// CASE A: SUDAH CHECK-IN → PROSES CHECK-OUT
		// =======================================================
		if err == nil {
			if existing.CheckOutTime != nil {
				return errors.New("anda sudah check-out hari ini")
			}

			existing.CheckOutTime = &now
			existing.Status = "completed"

			if err := tx.Save(&existing).Error; err != nil {
				return err
			}

			var idCardNumber string
			if employee.IDCardNumber != nil {
				idCardNumber = *employee.IDCardNumber
			}

			// Build response DTO
			info = dto.AttendanceInfo{
				ID:           existing.ID.String(),
				EmployeeID:   employee.ID.String(),
				ShiftID:      shift.ID.String(),
				ShiftName:    shift.ShiftName,
				StartTime:    shift.ShiftStartTime.Format("15:04"),
				EndTime:      shift.ShiftEndTime.Format("15:04"),
				IDCardNumber: idCardNumber,
				EmployeeName: employee.FullName,
				Date:         today,
				CheckInTime:  existing.CheckInTime.Format("15:04:05"),
				CheckOutTime: now.Format("15:04:05"),
				Status:       existing.Status,
				Latitude:     existing.Latitude,
				Longitude:    existing.Longitude,
				CreatedAt:    existing.CreatedAt.Format(time.RFC3339),
				UpdatedAt:    existing.UpdatedAt.Format(time.RFC3339),
			}

			return nil
		}

		// =======================================================
		// CASE B: BELUM ADA → PROSES CHECK-IN
		// =======================================================

		// Hitung keterlambatan
		shiftStartTime := shift.ShiftStartTime.In(loc)
		shiftStart := time.Date(
			now.Year(), now.Month(), now.Day(),
			shiftStartTime.Hour(), shiftStartTime.Minute(), 0, 0, loc,
		)

		allowedLate := shiftStart.Add(time.Minute * time.Duration(rule.MaxLateMinutes))

		status := "tepat waktu"
		if now.After(allowedLate) {
			status = "terlambat"
		}

		// Buat record check-in
		newAttendance := models.Attendance{
			ID:               uuid.New(),
			EmployeeID:       employeeID,
			ShiftID:          shift.ID,
			CompanyProfileID: companyProfileID,
			AttendanceRuleID: rule.ID,
			Date:             now,
			CheckInTime:      &now,
			Status:           status,
			Latitude:         req.Latitude,
			Longitude:        req.Longitude,
		}

		if err := tx.Create(&newAttendance).Error; err != nil {
			return err
		}

		var idCardNumber string
		if employee.IDCardNumber != nil {
			idCardNumber = *employee.IDCardNumber
		}

		// Build response DTO
		info = dto.AttendanceInfo{
			ID:           newAttendance.ID.String(),
			EmployeeID:   employee.ID.String(),
			ShiftID:      shift.ID.String(),
			ShiftName:    shift.ShiftName,
			StartTime:    shift.ShiftStartTime.Format("15:04"),
			EndTime:      shift.ShiftEndTime.Format("15:04"),
			IDCardNumber: idCardNumber,
			EmployeeName: employee.FullName,
			Date:         today,
			CheckInTime:  now.Format("15:04:05"),
			Status:       status,
			Latitude:     newAttendance.Latitude,
			Longitude:    newAttendance.Longitude,
			CreatedAt:    newAttendance.CreatedAt.Format(time.RFC3339),
			UpdatedAt:    newAttendance.UpdatedAt.Format(time.RFC3339),
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &info, nil
}
func (s *AttendanceService) GetAttendanceHistory(
	ctx context.Context,
	employeeID, companyProfileID uuid.UUID,
) (*dto.DataAttendance, error) {

	var attendances []models.Attendance
	var total int64

	// Base query
	q := s.DB.
		Model(&models.Attendance{}).
		Preload("Shift").
		Preload("Employee").
		Where("employee_id = ? AND company_profile_id = ?", employeeID, companyProfileID).
        Order("date DESC")

	// Count total rows
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	// ⭐️ FIX: Execute the actual query
	if err := q.Find(&attendances).Error; err != nil {
		return nil, err
	}

	// Build DTO
	result := make([]dto.AttendanceInfo, 0, len(attendances))

	for _, a := range attendances {

		// Safe employee fields
        empName := ""
        idCard := ""

        if a.Employee != nil {
            empName = a.Employee.FullName
            if a.Employee.IDCardNumber != nil {
                idCard = *a.Employee.IDCardNumber
            }
        }

        // Safe shift fields
        shiftName := ""
        startTime := ""
        endTime := ""

        if a.Shift != nil {
            shiftName = a.Shift.ShiftName
            startTime = a.Shift.ShiftStartTime.Format("15:04")
            endTime = a.Shift.ShiftEndTime.Format("15:04")
        }

		// Format check in/out
		checkIn := ""
		checkOut := ""
		if a.CheckInTime != nil {
			checkIn = a.CheckInTime.Format("15:04:05")
		}
		if a.CheckOutTime != nil {
			checkOut = a.CheckOutTime.Format("15:04:05")
		}

		result = append(result, dto.AttendanceInfo{
			ID:           a.ID.String(),
			EmployeeID:   a.EmployeeID.String(),
			ShiftID:      a.ShiftID.String(),
			ShiftName:    shiftName,
			StartTime:    startTime,
			EndTime:      endTime,
			IDCardNumber: idCard,
			EmployeeName: empName,
			Date:         helpers.DateFormat(a.Date),
			CheckInTime:  checkIn,
			CheckOutTime: checkOut,
			Status:       a.Status,
			Latitude:     a.Latitude,
			Longitude:    a.Longitude,
			CreatedAt:    helpers.DateFormat(a.CreatedAt),
			UpdatedAt:    helpers.DateFormat(a.UpdatedAt),
		})
	}

	return &dto.DataAttendance{
		Count: int(total),
		Data:  result,
	}, nil
}
