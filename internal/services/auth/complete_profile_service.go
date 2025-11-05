package services

import (
	"encoding/json"
	"fmt"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/utils"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompleteProfileServiceInterface interface {
	CompleteProfile(userID string, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer) (*dto.CompleteProfileResponse, error)
	LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error
}

type CompleteProfileService struct {
	DB *gorm.DB
}

func NewCompleteProfileService(db *gorm.DB) CompleteProfileServiceInterface {
	return &CompleteProfileService{
		DB: db,
	}
}

func (s *CompleteProfileService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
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

func (s *CompleteProfileService) CompleteProfile(userID string, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer) (*dto.CompleteProfileResponse, error) {
	var resp *dto.CompleteProfileResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Ambil user
		var user models.Users
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		// 2. Buat/Ambil company
		company, err := utils.GetOrCreateCompany(tx, req.CompanyName, req.PhoneNumber)
		if err != nil {
			return err
		}

		// 3. Update user Profile
		user.CompanyID = &company.ID
		user.NeedsProfile = false
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		// 4. Buat/Ambil employee
		employee, err := utils.GetOrCreateEmployee(tx, user, *company, req)
		if err != nil {
			return err
		}

		leaveTypes := []string{"annual", "sick", "unpaid"}
		leaveTypeJSON, _ := json.Marshal(leaveTypes)

		ticket := models.LeaveTicket{
			ID:          uuid.New(),
			EmployeeID:  employee.ID,
			LeaveType:   leaveTypeJSON,
			Quantity:    5,
			Used:        0,
			MaxQuantity: 5,
		}

		if err := tx.Create(&ticket).Error; err != nil {
			return fmt.Errorf("failed to create default leave ticket: %w", err)
		}

		// 5. Buat/Ambil admin role
		role, err := utils.GetOrCreateAdminRole(tx, user, *company)
		if err != nil {
			return err
		}

		// 6. Buat/Ambil admin permission Admin
		if err := utils.SeedAdminPermission(tx, company.ID); err != nil {
			return err
		}

		var adminPerm models.Permissions
		if err := tx.Where("company_id = ? AND name = ?", company.ID, "all:all").First(&adminPerm).Error; err != nil {
			return fmt.Errorf("failed to load admin permission: %w", err)
		}
		if err := tx.Model(role).Association("Permissions").Replace(&[]models.Permissions{adminPerm}); err != nil {
			return fmt.Errorf("failed to assign admin permission: %w", err)
		}

		// 7. Buat/Ambil default permissions
		if err := utils.SeedDefaultPermissions(tx, company.ID); err != nil {
			return err
		}

		// 8. Set attributes user
		attrs := map[string]interface{}{
			"role":    "admin",
			"role_id": role.ID.String(),
		}
		attrJSON, _ := json.Marshal(attrs)
		user.Attributes = attrJSON
		if err := tx.Save(&user).Error; err != nil {
			return fmt.Errorf("failed to save user attributes: %w", err)
		}

		// 9. Casbin policy binding (domain per company)
		domain := "company:" + company.ID.String()
		roleKey := "role:" + role.Name + "_" + company.ID.String()
		userKey := "user:" + user.ID.String()

		// roleKey punya akses penuh pada domain company ini
		_, _ = enforcer.AddPolicy(roleKey, domain, "*", "*")
		// mapping user -> role di domain itu
		_, _ = enforcer.AddGroupingPolicy(userKey, roleKey, domain)
		_ = enforcer.SavePolicy()

		// 10. Generate JWT
		token, err := utils.GenerateJWT(user.ID.String(), "admin", company.ID.String(), role.ID.String(), attrs)
		if err != nil {
			return err
		}

		// 11. Logging
		if err := s.LogAction(user.ID, company.ID, "complete profile"); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// 12. Response
		resp = &dto.CompleteProfileResponse{
			Message:     "Profile completed successfully",
			AccessToken: token,
			Data: dto.CompleteProfilePayload{
				UserID:       user.ID.String(),
				Name:         req.Name,
				Email:        user.Email,
				PhoneNumber:  req.PhoneNumber,
				CompanyName:  company.Name,
				Role:         role.Name,
				NeedsProfile: user.NeedsProfile,
			},
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}
