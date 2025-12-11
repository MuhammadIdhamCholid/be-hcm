package services

import (
	"context"
	"fmt"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompleteProfileServiceInterface interface {
	CompleteProfile(userID uuid.UUID, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer, ipAddress string) (*dto.AuthResponse, error)
}

type CompleteProfileService struct {
	DB *gorm.DB
}

func NewCompleteProfileService(db *gorm.DB) CompleteProfileServiceInterface {
	return &CompleteProfileService{
		DB: db,
	}
}

func (s *CompleteProfileService) CompleteProfile(userID uuid.UUID, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer, ipAddress string) (*dto.AuthResponse, error) {

	var (
		resp        *dto.AuthResponse
		accessToken string
	)

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		company, err := utils.CreateCompany(tx, req.CompanyName)
		if err != nil {
			return err
		}

		if err := utils.SeedWorkDays(tx, company.ID); err != nil {
			return fmt.Errorf("failed seed work days: %w", err)
		}

		// assign ke user
		user.CompanyProfileID = &company.ID
		user.NeedsProfile = false
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed update user: %w", err)
		}

		employee, err := utils.CreateEmployee(tx, user, *company, req)
		if err != nil {
			return fmt.Errorf("failed create employee: %w", err)
		}

		employee.FullName = req.Name
		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed update employee name: %w", err)
		}

		if err := utils.CreateLeaveTicket(tx, company.ID, employee.ID, 12); err != nil {
			return fmt.Errorf("failed create leave ticket: %w", err)
		}

		ctx := context.Background()
		_ = database.RedisClient.Del(ctx, "user_profile_complete:"+user.ID.String())

		var totalEmp int64
		if err := tx.Model(&models.Employee{}).
			Where("company_profile_id = ?", company.ID).
			Count(&totalEmp).Error; err != nil {
			return fmt.Errorf("failed count employees: %w", err)
		}

		company.EmployeeCount = int(totalEmp)
		_ = tx.Save(&company).Error

		var trialExists int64
		if err := tx.Model(&models.CompanyPackageHistory{}).
			Where("company_profile_id = ? AND is_trial = TRUE", company.ID).
			Count(&trialExists).Error; err != nil {
			return fmt.Errorf("failed check trial: %w", err)
		}

		if trialExists == 0 {
			var basicPkg models.Package
			if err := tx.Where("name = ?", "Basic").First(&basicPkg).Error; err != nil {
				return fmt.Errorf("failed load package basic: %w", err)
			}

			now := time.Now()
			end := now.AddDate(0, 0, basicPkg.DurationDays)

			history := models.CompanyPackageHistory{
				ID:               uuid.New(),
				CompanyProfileID: company.ID,
				PackageID:        basicPkg.ID,
				StartDate:        now,
				EndDate:          &end,
				IsTrial:          true,
				IsActive:         true,
			}
			_ = tx.Create(&history).Error

			company.CurrentPackageID = &basicPkg.ID
			company.CurrentPackage = &basicPkg
			_ = tx.Save(&company).Error
		}

		role, err := utils.CreateAdminRole(tx, user, *company)
		if err != nil {
			return err
		}

		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
			return err
		}

		if err := tx.Preload("Permissions").First(&role, "id = ?", role.ID).Error; err != nil {
			return err
		}

		domain := "company:" + company.ID.String()
		roleKey := "role:" + role.Name + "_" + company.ID.String()
		userKey := "user:" + user.ID.String()

		enforcer.AddPolicy(roleKey, domain, "*", "*")
		enforcer.AddGroupingPolicy(userKey, roleKey, domain)
		_ = enforcer.SavePolicy()

		permissionNames := make([]string, len(role.Permissions))
		permissionInfos := make([]dto.PermissionInfo, len(role.Permissions))

		for i, p := range role.Permissions {
			permissionNames[i] = p.Name

			permissionInfos[i] = dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			}
		}

		accessToken, err = utils.GenerateJWT(
			user.ID.String(),
			role.Name,
			company.ID.String(),
			role.ID.String(),
			employee.ID.String(),
			permissionNames,
		)
		if err != nil {
			return fmt.Errorf("failed generate jwt: %w", err)
		}

		_ = utils.LogAction(tx, user.ID, company.ID, "completed profile", ipAddress)

		resp = &dto.AuthResponse{
			AccessToken:  accessToken,
			OtpRequest:   false,
			NeedsProfile: false,
			UserInfo: dto.UserInfo{
				ID:         user.ID.String(),
				EmployeeID: employee.ID.String(),
				Name:       employee.FullName,
				Email:      user.Email,
				Role:       role.Name,
				Permission: permissionInfos,
				Verified:   user.IsVerified,
			},
			CompanyInfo: dto.CompanyInfo{
				ID:            company.ID.String(),
				CompanyName:   company.Name,
				IsActive:      true,
				IsTrial:       trialExists == 0,
				EmployeeCount: company.EmployeeCount,
				StartDate:     time.Now().Format("02 January 2006"),
				EndDate:       time.Now().AddDate(0, 0, 30).Format("02 January 2006"),
				PackageName: func() string {
					if company.CurrentPackage != nil {
						return company.CurrentPackage.Name
					}
					return ""
				}(),
			},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}
