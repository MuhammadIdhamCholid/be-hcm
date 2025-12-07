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

// func (s *CompleteProfileService) CompleteProfile(userID uuid.UUID, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer, ipAddress string) (*dto.AuthResponse, error) {
// 	var (
// 		resp  *dto.AuthResponse
// 		token string
// 	)

// 	err := s.DB.Transaction(func(tx *gorm.DB) error {
// 		var user models.User
// 		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
// 			return fmt.Errorf("user not found: %w", err)
// 		}

// 		company, err := utils.CreateCompany(tx, req.CompanyName)
// 		if err != nil {
// 			return err
// 		}

// 		user.CompanyProfileID = &company.ID
// 		user.NeedsProfile = false
// 		if err := tx.Save(&user).Error; err != nil {
// 			return fmt.Errorf("failed to update user: %w", err)
// 		}

// 		employee, err := utils.CreateEmployee(tx, user, *company, req)
// 		if err != nil {
// 			return fmt.Errorf("failed to get or create employee: %w", err)
// 		}
// 		employee.FullName = req.Name
// 		if err := tx.Save(&employee).Error; err != nil {
// 			return fmt.Errorf("failed to update employee name: %w", err)
// 		}

// 		// setelah employee berhasil dibuat/diupdate
// 		if err := utils.CreateLeaveTicket(tx, company.ID, employee.ID, 12); err != nil {
// 			return fmt.Errorf("failed to create leave ticket: %w", err)
// 		}

// 		// Cache cleanup
// 		ctx := context.Background()
// 		cacheKey := "user_profile_complete:" + user.ID.String()
// 		_ = database.RedisClient.Del(ctx, cacheKey).Err()

// 		// Update employee count di company
// 		var employeeCount int64
// 		if err := tx.Model(&models.Employee{}).Where("company_profile_id = ?", company.ID).Count(&employeeCount).Error; err != nil {
// 			return fmt.Errorf("failed to count employees: %w", err)
// 		}
// 		company.EmployeeCount = int(employeeCount)
// 		_ = tx.Save(&company).Error

// 		// Set paket trial jika belum ada
// 		var existingTrial int64
// 		if err := tx.Model(&models.CompanyPackageHistory{}).
// 			Where("company_profile_id = ? AND is_trial = TRUE", company.ID).Count(&existingTrial).Error; err != nil {
// 			return fmt.Errorf("failed to check existing trial: %w", err)
// 		}
// 		if existingTrial == 0 {
// 			var basicPkg models.Package
// 			if err := tx.Where("name = ?", "Basic").First(&basicPkg).Error; err != nil {
// 				return fmt.Errorf("failed to load Basic package: %w", err)
// 			}
// 			now := time.Now()
// 			end := now.AddDate(0, 0, basicPkg.DurationDays)
// 			history := models.CompanyPackageHistory{
// 				ID:               uuid.New(),
// 				CompanyProfileID: company.ID,
// 				PackageID:        basicPkg.ID,
// 				StartDate:        now,
// 				EndDate:          &end,
// 				IsTrial:          true,
// 				IsActive:         true,
// 			}
// 			_ = tx.Create(&history).Error

// 			company.CurrentPackageID = &basicPkg.ID
// 			company.CurrentPackage = &basicPkg
// 			_ = tx.Save(&company).Error
// 		}

// 		// Role dan permissions
// 		role, err := utils.CreateAdminRole(tx, user, *company)
// 		if err != nil {
// 			return err
// 		}
// 		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
// 			return err
// 		}
// 		_ = tx.Save(&user).Error

// 		domain := "company:" + company.ID.String()
// 		roleKey := "role:" + role.Name + "_" + company.ID.String()
// 		userKey := "user:" + user.ID.String()
// 		enforcer.AddPolicy(roleKey, domain, "*", "*")
// 		enforcer.AddGroupingPolicy(userKey, roleKey, domain)
// 		_ = enforcer.SavePolicy()

// 		if err := tx.Preload("Permissions").First(&role, "id = ?", role.ID).Error; err != nil {
// 			return err
// 		}

// 		permissionInfos := make([]dto.PermissionInfo, len(role.Permissions))
// 		permissionNames := make([]string, len(role.Permissions))
// 		for i, p := range role.Permissions {
// 			permissionInfos[i] = dto.PermissionInfo{
// 				ID:       p.ID.String(),
// 				Name:     p.Name,
// 				Action:   p.Action,
// 				Resource: p.Resource,
// 			}
// 			permissionNames[i] = p.Name
// 		}

// 		// Generate JWT
// 		token, err = utils.GenerateJWT(
// 			user.ID.String(),
// 			employee.ID.String(),
// 			company.ID.String(),
// 			role.ID.String(),
// 			role.Name,
// 			permissionNames,
// 		)
// 		if err != nil {
// 			return fmt.Errorf("failed to generate jwt: %w", err)
// 		}

// 		// Log
// 		_ = utils.LogAction(tx, user.ID, company.ID, "completed profile", ipAddress)

// 		resp = &dto.AuthResponse{
// 			AccessToken:  token,
// 			OtpRequest:   false,
// 			NeedsProfile: false,
// 			UserInfo: dto.UserInfo{
// 				ID:         user.ID.String(),
// 				EmployeeID: user.Employees[0].ID.String(),
// 				Name:       employee.FullName,
// 				Email:      user.Email,
// 				Role:       role.Name,
// 				Permission: permissionInfos,
// 				Verified:   user.IsVerified,
// 			},
// 			CompanyInfo: dto.CompanyInfo{
// 				ID:            company.ID.String(),
// 				CompanyName:   req.CompanyName,
// 				IsActive:      true,
// 				IsTrial:       true,
// 				EmployeeCount: company.EmployeeCount,
// 				StartDate:     time.Now().Format("31 Januari 2006"),
// 				EndDate:       time.Now().AddDate(0, 0, 30).Format("31 Januari 2006"),
// 				PackageName:   "",
// 			},
// 		}

// 		if company.CurrentPackage != nil {
// 			resp.CompanyInfo.PackageName = company.CurrentPackage.Name
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}
// 	return resp, nil
// }

func (s *CompleteProfileService) CompleteProfile(
	userID uuid.UUID,
	req dto.CompleteProfileRequest,
	enforcer *casbin.Enforcer,
	ipAddress string,
) (*dto.AuthResponse, error) {

	var (
		resp            *dto.AuthResponse
		accessToken     string
	)

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		// ==========================================================
		// 1. Ambil user
		// ==========================================================
		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		// ==========================================================
		// 2. Buat company baru
		// ==========================================================
		company, err := utils.CreateCompany(tx, req.CompanyName)
		if err != nil {
			return err
		}

		// assign ke user
		user.CompanyProfileID = &company.ID
		user.NeedsProfile = false
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed update user: %w", err)
		}

		// ==========================================================
		// 3. Buat employee untuk user ini
		// ==========================================================
		employee, err := utils.CreateEmployee(tx, user, *company, req)
		if err != nil {
			return fmt.Errorf("failed create employee: %w", err)
		}

		employee.FullName = req.Name
		if err := tx.Save(&employee).Error; err != nil {
			return fmt.Errorf("failed update employee name: %w", err)
		}

		// ==========================================================
		// 4. Buat Leave Ticket awal
		// ==========================================================
		if err := utils.CreateLeaveTicket(tx, company.ID, employee.ID, 12); err != nil {
			return fmt.Errorf("failed create leave ticket: %w", err)
		}

		// ==========================================================
		// 5. Clear redis temporary cache
		// ==========================================================
		ctx := context.Background()
		_ = database.RedisClient.Del(ctx, "user_profile_complete:"+user.ID.String())

		// ==========================================================
		// 6. Update employee count company
		// ==========================================================
		var totalEmp int64
		if err := tx.Model(&models.Employee{}).
			Where("company_profile_id = ?", company.ID).
			Count(&totalEmp).Error; err != nil {
			return fmt.Errorf("failed count employees: %w", err)
		}

		company.EmployeeCount = int(totalEmp)
		_ = tx.Save(&company).Error

		// ==========================================================
		// 7. Apply trial package jika belum ada
		// ==========================================================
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

		// ==========================================================
		// 8. Role & Permissions untuk owner
		// ==========================================================
		role, err := utils.CreateAdminRole(tx, user, *company)
		if err != nil {
			return err
		}

		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
			return err
		}

		// preload role permissions
		if err := tx.Preload("Permissions").First(&role, "id = ?", role.ID).Error; err != nil {
			return err
		}

		// ==========================================================
		// 9. Tambah policy casbin
		// ==========================================================
		domain := "company:" + company.ID.String()
		roleKey := "role:" + role.Name + "_" + company.ID.String()
		userKey := "user:" + user.ID.String()

		enforcer.AddPolicy(roleKey, domain, "*", "*")
		enforcer.AddGroupingPolicy(userKey, roleKey, domain)
		_ = enforcer.SavePolicy()

		// ==========================================================
		// 10. Generate JWT
		// ==========================================================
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

		// ==========================================================
		// 11. Log
		// ==========================================================
		_ = utils.LogAction(tx, user.ID, company.ID, "completed profile", ipAddress)

		// ==========================================================
		// 12. Build response
		// ==========================================================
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
				PackageName:   func() string {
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
