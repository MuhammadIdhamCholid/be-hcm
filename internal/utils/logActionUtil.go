package utils

import (
	"fmt"
	"humadify/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ip string) error {
	var employee models.Employee
	employeeName := "New User"

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	}

	var companyProfileID *uuid.UUID
	if companyID != uuid.Nil {
		companyProfileID = &companyID
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ip,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("gagal membuat log: %w", err)
	}

	return nil
}
