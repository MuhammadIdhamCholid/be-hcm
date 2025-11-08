package utils

import (
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"

	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func strPtr(s string) *string {
	return &s
}


func GetOrCreateCompany(db *gorm.DB, name string) (*models.CompanyProfile, error) {
	var company models.CompanyProfile

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("name = ?", name).First(&company).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				var basicPackage models.Package
				if err := tx.Where("name = ?", "Basic").First(&basicPackage).Error; err != nil {
					return fmt.Errorf("failed to load basic package: %w", err)
				}

				var lastCompany models.CompanyProfile
				var lastIDNum int
				if err := tx.Order("created_at DESC").First(&lastCompany).Error; err == nil && lastCompany.IDCompany != nil {
					if _, err := fmt.Sscanf(*lastCompany.IDCompany, "HD-%04d", &lastIDNum); err != nil {
						return fmt.Errorf("failed to parse IDCompany: %w", err)
					}
				}
				newIDNum := lastIDNum + 1
				idCompanyStr := fmt.Sprintf("HD-%04d", newIDNum)

				now := time.Now()
				trialEnd := now.AddDate(0, 0, basicPackage.DurationDays)

				company = models.CompanyProfile{
					ID:                 uuid.New(),
					IDCompany:          &idCompanyStr,
					CurrentPackageID:   &basicPackage.ID,
					Name:               name,
					EmployeeCount:      0,
					BussinessType:      "-",
					EmailAddress:       strPtr("-"),
					PhoneNumberCompany: strPtr("-"),
					Website:            strPtr("-"),
					NPWP:               strPtr("-"),
					FoundedYear:        strPtr("-"),
					Instagram:          strPtr("-"),
					Facebook:           strPtr("-"),
					Youtube:            strPtr("-"),
					RegionCode:         strPtr("-"),
					Address:            strPtr("-"),
					OwnerName:          strPtr("-"),
					OwnerPosition:      strPtr("-"),
					OwnerEmail:         strPtr("-"),
					OwnerPhoneNumber:   strPtr("-"),
					CreatedAt:          now,
					UpdatedAt:          now,
				}

				if err := tx.Create(&company).Error; err != nil {
					return fmt.Errorf("failed to create company: %w", err)
				}

				history := models.CompanyPackageHistory{
					ID:               uuid.New(),
					CompanyProfileID: company.ID,
					PackageID:        basicPackage.ID,
					StartDate:        now,
					EndDate:          &trialEnd,
					IsTrial:          true,
					IsActive:         true,
					CreatedAt:        now,
				}

				if err := tx.Create(&history).Error; err != nil {
					return fmt.Errorf("failed to create company package history: %w", err)
				}

			} else {
				return fmt.Errorf("failed to query company: %w", err)
			}
		}

		var employeeCount int64
		if err := tx.Model(&models.Employee{}).
			Where("company_profile_id = ?", company.ID).
			Count(&employeeCount).Error; err != nil {
			return fmt.Errorf("failed to count employees: %w", err)
		}
		company.EmployeeCount = int(employeeCount)

		var activeHistory models.CompanyPackageHistory
		if err := tx.Preload("Package").
			Where("company_profile_id = ? AND is_active = true", company.ID).
			Order("created_at DESC").
			First(&activeHistory).Error; err == nil {
			company.CurrentPackageID = &activeHistory.PackageID
			company.CurrentPackage = activeHistory.Package
			if err := tx.Save(&company).Error; err != nil {
				return fmt.Errorf("failed to save company: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &company, nil
}

func GetOrCreateEmployee(db *gorm.DB, user models.User, company models.CompanyProfile, req dto.CompleteProfileRequest) (*models.Employee, error) {
	var employee models.Employee

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, company.ID).
			First(&employee).Error; err != nil {

			if err == gorm.ErrRecordNotFound {
				role, err := GetOrCreateAdminRole(tx, user, company)
				if err != nil {
					return fmt.Errorf("failed to get or create admin role: %w", err)
				}

				now := time.Now()

				employee = models.Employee{
					ID:                  uuid.New(),
					UserID:              user.ID,
					CompanyProfileID:    company.ID,
					RoleID:              role.ID,
					FullName:            req.Name,
					BirthPlace:          strPtr("-"),
					BirthDate:           nil,
					Gender:              strPtr("-"),
					KTPNumber:           strPtr("-"),
					NPWPNumber:          strPtr("-"),
					MaritalStatus:       strPtr("-"),
					BPJSForHealth:       strPtr("-"),
					BPJSForWork:         strPtr("-"),
					Address:             strPtr("-"),
					PhoneNumber:         strPtr("-"),
					DomicileAddress:     strPtr("-"),
					EmergencyPhone:      strPtr("-"),
					LastEducation:       strPtr("-"),
					EducationBackground: nil,
					Certification:       nil,
					IDCardNumber:        strPtr("-"),
					JoinedDate:          nil,
					PKWTTNumber:         strPtr("-"),
					EmploymentStatus:    "-",
					ResignDate:          nil,
					Status:              "-",
					BloodType:           strPtr("-"),
					HealthStatus:        strPtr("-"),
					MedicalRecord:       strPtr("-"),
					BankAccountNumber:   strPtr("-"),
					TotalIncome:         nil,
					Picture:             strPtr("-"),
					CreatedAt:           now,
					UpdatedAt:           now,
				}

				if err := tx.Create(&employee).Error; err != nil {
					return fmt.Errorf("failed to create employee: %w", err)
				}

			} else {
				return fmt.Errorf("failed to query employee: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &employee, nil
}

// func GetOrCreateAdminRole(db *gorm.DB, user models.User, company models.CompanyProfile) (*models.Role, error) {
// 	var role models.Role

// 	err := db.Transaction(func(tx *gorm.DB) error {
// 		if err := tx.Where("name = ? AND company_profile_id = ?", "admin", company.ID).
// 			First(&role).Error; err != nil {

// 			if err == gorm.ErrRecordNotFound {
// 				now := time.Now()

// 				role = models.Role{
// 					ID:               uuid.New(),
// 					CompanyProfileID: company.ID,
// 					Name:             "Admin",
// 					Description:      "Administrator role with full permissions",
// 					CreatedAt:        now,
// 					UpdatedAt:        now,
// 				}

// 				if err := tx.Create(&role).Error; err != nil {
// 					return fmt.Errorf("failed to create admin role: %w", err)
// 				}

// 			} else {
// 				return fmt.Errorf("failed to query role: %w", err)
// 			}
// 		}
// 		return nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	return &role, nil
// }

func GetOrCreateAdminRole(db *gorm.DB, user models.User, company models.CompanyProfile) (*models.Role, error) {
	var role models.Role

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("name = ? AND company_profile_id = ?", "Admin", company.ID).
			Preload("Permissions").
			First(&role).Error; err != nil {

			if err == gorm.ErrRecordNotFound {
				now := time.Now()
				role = models.Role{
					ID:               uuid.New(),
					CompanyProfileID: company.ID,
					Name:             "Admin",
					Description:      "Administrator role with full permissions",
					CreatedAt:        now,
					UpdatedAt:        now,
				}

				// 💾 Simpan role baru
				if err := tx.Create(&role).Error; err != nil {
					return fmt.Errorf("failed to create admin role: %w", err)
				}
			} else {
				return fmt.Errorf("failed to query admin role: %w", err)
			}
		}

		allPermission, err := SeedAdminPermission(tx, company.ID)
		if err != nil {
			return fmt.Errorf("failed to seed admin permission: %w", err)
		}

		var hasPermission bool
		for _, p := range role.Permissions {
			if p.ID == allPermission.ID {
				hasPermission = true
				break
			}
		}
		if !hasPermission {
			if err := tx.Model(&role).Association("Permissions").Append(allPermission); err != nil {
				return fmt.Errorf("failed to assign all:all permission to admin role: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &role, nil
}
