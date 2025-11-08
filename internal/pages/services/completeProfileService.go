package services

import (
	"context"
	"encoding/json"
	"fmt"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"log"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompleteProfileServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error
	CompleteProfile(userID uuid.UUID, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer, ipAddress string) (*dto.CompleteProfileResponse, error)
}

type CompleteProfileService struct {
	DB *gorm.DB
}

func NewCompleteProfileService(db *gorm.DB) CompleteProfileServiceInterface {
	return &CompleteProfileService{
		DB: db,
	}
}

func (s *CompleteProfileService) LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error {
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
		CompanyProfileID: &companyID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *CompleteProfileService) CompleteProfile(userID uuid.UUID, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer, ipAddress string) (*dto.CompleteProfileResponse, error) {
	var (
		resp  *dto.CompleteProfileResponse
		token string
	)
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		company, err := utils.GetOrCreateCompany(tx, req.CompanyName)
		if err != nil {
			return err
		}

		user.CompanyProfileID = &company.ID
		user.NeedsProfile = false
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		ctx := context.Background()
		cacheKey := "user_profile_complete:" + user.ID.String()
		if err := database.RedisClient.Del(ctx, cacheKey).Err(); err != nil {
			log.Printf("failed to delete redis cache for user %s: %v", user.ID, err)
		}

		employee, err := utils.GetOrCreateEmployee(tx, user, *company, req)
		if err != nil {
			return fmt.Errorf("failed to create employee: %w", err)
		}

		var employeeCount int64
		if err := tx.Model(&models.Employee{}).
			Where("company_profile_id = ?", company.ID).
			Count(&employeeCount).Error; err != nil {
			return fmt.Errorf("failed to count employees: %w", err)
		}

		company.EmployeeCount = int(employeeCount)
		if err := tx.Save(&company).Error; err != nil {
			return fmt.Errorf("failed to update employee count: %w", err)
		}

		var existingTrial int64
		if err := tx.Model(&models.CompanyPackageHistory{}).
			Where("company_profile_id = ? AND is_trial = TRUE", company.ID).
			Count(&existingTrial).Error; err != nil {
			return fmt.Errorf("failed to check existing trial: %w", err)
		}

		if existingTrial == 0 {
			var basicPkg models.Package
			if err := tx.Where("name = ?", "Basic").First(&basicPkg).Error; err != nil {
				return fmt.Errorf("failed to load Basic package: %w", err)
			}

			now := time.Now()
			end := now.AddDate(0, 0, basicPkg.DurationDays)

			packageHistory := models.CompanyPackageHistory{
				ID:               uuid.New(),
				CompanyProfileID: company.ID,
				PackageID:        basicPkg.ID,
				StartDate:        now,
				EndDate:          &end,
				IsTrial:          true,
				IsActive:         true,
				CreatedAt:        time.Now(),
			}

			if err := tx.Create(&packageHistory).Error; err != nil {
				return fmt.Errorf("failed to assign Basic trial package: %w", err)
			}

			company.CurrentPackageID = &basicPkg.ID
			company.CurrentPackage = &basicPkg
			if err := tx.Save(&company).Error; err != nil {
				return fmt.Errorf("failed to update current package: %w", err)
			} else {
				var activeHistory models.CompanyPackageHistory
				if err := tx.Where("company_profile_id = ? AND is_trial = TRUE", company.ID).
					Preload("Package").
					First(&activeHistory).Error; err == nil {
					company.CurrentPackageID = &activeHistory.PackageID
					company.CurrentPackage = activeHistory.Package
				}
			}
		}

		leaveTypes := []string{
			"annual",
			"sick",
			"give-birth",
			"grief",
			"marriage",
		}

		for _, leaveType := range leaveTypes {
			var existingTicket models.LeaveTicket
			err := tx.Where("employee_id = ? AND company_profile_id = ? AND leave_type = ? AND year = ?",
				employee.ID, company.ID, leaveType, time.Now().Year()).First(&existingTicket).Error

			if err == gorm.ErrRecordNotFound {
				ticket := models.LeaveTicket{
					ID:               uuid.New(),
					CompanyProfileID: company.ID,
					EmployeeID:       employee.ID,
					LeaveType:        leaveType,
					Year:             time.Now().Year(),
					MaxQuantity:      5,
					Used:             0,
					CreatedAt:        time.Now(),
					UpdatedAt:        time.Now(),
				}
				if err := tx.Create(&ticket).Error; err != nil {
					return fmt.Errorf("failed to create default leave ticket (%s): %w", leaveType, err)
				}
			} else if err != nil {
				return fmt.Errorf("failed to check existing leave ticket (%s): %w", leaveType, err)
			}
		}

		role, err := utils.GetOrCreateAdminRole(tx, user, *company)
		if err != nil {
			return err
		}

		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
			return err
		}

		attrs := map[string]interface{}{
			"role":    "Admin",
			"role_id": role.ID.String(),
		}
		attrJSON, _ := json.Marshal(attrs)
		user.Attributes = attrJSON
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed to save user attributes: %w", err)
		}

		domain := "company:" + company.ID.String()
		roleKey := "role:" + role.Name + "_" + company.ID.String()
		userKey := "user:" + user.ID.String()
		if _, err := enforcer.AddPolicy(roleKey, domain, "*", "*"); err != nil {
			log.Printf("failed to add casbin policy: %v", err)
		}
		if _, err := enforcer.AddGroupingPolicy(userKey, roleKey, domain); err != nil {
			log.Printf("failed to add group casbin policy: %v", err)
		}
		if err = enforcer.SavePolicy(); err != nil {
			log.Printf("failed to save casbin policy: %v", err)
		}

		token, err = utils.GenerateJWT(
			user.ID.String(),
			role.Name,
			company.ID.String(),
			role.ID.String(),
			employee.ID.String(),
			attrs,
		)
		if err != nil {
			return fmt.Errorf("failed to generate jwt: %w", err)
		}

		if err := s.LogAction(tx, user.ID, company.ID, "registered", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var pkgHistory models.CompanyPackageHistory
		if err := tx.Where("company_profile_id = ? AND is_active = ?", company.ID, true).
			Order("created_at DESC").
			Preload("Package").
			First(&pkgHistory).Error; err != nil {
			if err != gorm.ErrRecordNotFound {
				return fmt.Errorf("failed to get active company package history: %w", err)
			}
		}

		trialEndsStr := "N/A"
		if pkgHistory.EndDate != nil {
			trialEndsStr = pkgHistory.EndDate.Format("02 January 2006")
		}

		isActive := pkgHistory.IsActive

		respPayload := dto.CompleteProfilePayload{
			UserID:           user.ID.String(),
			EmployeeID:       employee.ID.String(),
			CompanyProfileID: company.ID.String(),
			Name:             req.Name,
			Email:            user.Email,
			PhoneNumber:      req.PhoneNumber,
			CompanyName:      req.CompanyName,
			Role:             role.Name,
			NeedsProfile:     user.NeedsProfile,
			EmployeeCount:    company.EmployeeCount,
			IsActive:         isActive,
			TrialEnd:         trialEndsStr,
		}

		resp = &dto.CompleteProfileResponse{
			Message:     "Profile completed successfully",
			AccessToken: token,
			Data:        respPayload,
		}

		var packages []models.Package
		if err := s.DB.Find(&packages).Error; err == nil {
			go func() {
				if err := utils.SendCompanyNotificationEmail(user.Email, company, packages); err != nil {
					log.Printf("failed to send company notification email: %v", err)
				}
			}()
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}
