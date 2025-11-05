package services

import (
	"fmt"
	"time"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoleServiceInterface interface {
	LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error
	SearchRoles(companyID uuid.UUID, keyword string) ([]dto.RolePayload, error)
	GetAllRoles(companyID uuid.UUID) ([]dto.RolePayload, error)
	GetAllPermissions(companyID uuid.UUID) ([]dto.PermissionPayload, error)
	CreateRoleWithPermissions(userID uuid.UUID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error)
	UpdateRoleWithPermissions(roleID, userID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error)
	DeleteRole(userID, roleID, companyID uuid.UUID) (*dto.RoleResponse, error)
}

type RoleService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

var _ RoleServiceInterface = (*RoleService)(nil)

func NewRoleService(db *gorm.DB, enforcer *casbin.Enforcer) RoleServiceInterface {
	return &RoleService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *RoleService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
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

func (s *RoleService) SearchRoles(companyID uuid.UUID, keyword string) ([]dto.RolePayload, error) {
	var roles []models.Role

	query := s.DB.Preload("Permissions").Where("company_id = ?", companyID)

	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", like, like)
	}

	if err := query.Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to search roles: %w", err)
	}

	var results []dto.RolePayload
	for _, role := range roles {
		var perms []dto.PermissionInfo
		for _, p := range role.Permissions {
			perms = append(perms, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		results = append(results, dto.RolePayload{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permissions: perms,
		})
	}

	return results, nil
}

func (s *RoleService) GetAllPermissions(companyID uuid.UUID) ([]dto.PermissionPayload, error) {
	var permissions []models.Permissions

	// Ambil semua data permission
	if err := s.DB.Find(&permissions).Error; err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	// Mapping ke DTO
	var results []dto.PermissionPayload
	for _, perm := range permissions {
		results = append(results, dto.PermissionPayload{
			ID:       perm.ID,
			Name:     perm.Name,
			Action:   perm.Action,
			Resource: perm.Resource,
		})
	}

	return results, nil
}

func (s *RoleService) GetAllRoles(companyID uuid.UUID) ([]dto.RolePayload, error) {
	var roles []models.Role

	if err := s.DB.Preload("Permissions").
		Where("company_id = ?", companyID).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}

	var results []dto.RolePayload
	for _, role := range roles {
		var perms []dto.PermissionInfo
		for _, p := range role.Permissions {
			perms = append(perms, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		results = append(results, dto.RolePayload{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permissions: perms,
		})
	}

	return results, nil
}

func (s *RoleService) CreateRoleWithPermissions(userID uuid.UUID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error) {
	var resp *dto.RoleResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if len(req.PermissionIDs) == 0 {
			return fmt.Errorf("permission are required")
		}

		// Buat role baru
		role := models.Role{
			ID:          uuid.New(),
			Name:        req.Name,
			Description: req.Description,
			CompanyID:   &companyID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := tx.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}

		// Ambil permissions sesuai ID
		var perms []models.Permissions
		if err := tx.Where("id IN ? AND company_id = ?", req.PermissionIDs, companyID).Find(&perms).Error; err != nil {
			return fmt.Errorf("failed to find permissions: %w", err)
		}

		// Validasi: semua PermissionID harus ditemukan
		if len(perms) != len(req.PermissionIDs) {
			return fmt.Errorf("permission are required")
		}

		// Assign permissions ke role
		if err := tx.Model(&role).Association("Permissions").Replace(&perms); err != nil {
			return fmt.Errorf("failed to assign permissions: %w", err)
		}

		// Tambahkan policy Casbin
		domain := "company:" + companyID.String()
		roleKey := "role:" + role.Name + "_" + companyID.String()
		for _, p := range perms {
			_, _ = s.Enforcer.AddPolicy(roleKey, domain, p.Resource, p.Action)
		}
		_ = s.Enforcer.SavePolicy()

		// Logging
		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		logMsg := fmt.Sprintf("create role with permissions by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		// Build response
		var permInfos []dto.PermissionInfo
		for _, p := range perms {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RoleResponse{
			Message: "Role created successfully",
			Data: dto.RolePayload{
				ID:          role.ID,
				Name:        role.Name,
				Description: role.Description,
				Permissions: permInfos,
			},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *RoleService) UpdateRoleWithPermissions(roleID, userID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error) {
	var resp *dto.RoleResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_id = ?", roleID, companyID).First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		role.Name = req.Name
		role.Description = req.Description
		role.UpdatedAt = time.Now()

		if err := tx.Save(&role).Error; err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}

		var perms []models.Permissions
		if err := tx.Where("id IN ? AND company_id = ?", req.PermissionIDs, companyID).Find(&perms).Error; err != nil {
			return fmt.Errorf("failed to find permissions: %w", err)
		}
		if err := tx.Model(&role).Association("Permissions").Replace(&perms); err != nil {
			return fmt.Errorf("failed to update permissions: %w", err)
		}

		domain := "company:" + companyID.String()
		roleKey := "role:" + role.Name + "_" + companyID.String()

		_, _ = s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain)

		for _, p := range perms {
			_, _ = s.Enforcer.AddPolicy(roleKey, domain, p.Resource, p.Action)
		}
		_ = s.Enforcer.SavePolicy()

		// Logging
		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		logMsg := fmt.Sprintf("update role with permissions by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var permInfos []dto.PermissionInfo
		for _, p := range perms {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RoleResponse{
			Message: "Role updated successfully",
			Data: dto.RolePayload{
				ID:          role.ID,
				Name:        role.Name,
				Description: role.Description,
				Permissions: permInfos,
			},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *RoleService) DeleteRole(userID, roleID, companyID uuid.UUID) (*dto.RoleResponse, error) {
	var resp *dto.RoleResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_id = ?", roleID, companyID).First(&role).Error; err != nil {
			return fmt.Errorf("role not found: %w", err)
		}

		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("failed to clear role permissions: %w", err)
		}

		domain := "company:" + companyID.String()
		roleKey := "role:" + role.Name + "_" + companyID.String()
		_, _ = s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain)
		_ = s.Enforcer.SavePolicy()

		if err := tx.Delete(&role).Error; err != nil {
			return fmt.Errorf("failed to delete role: %w", err)
		}

		// Logging
		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_id = ?", userID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		logMsg := fmt.Sprintf("delete role with permissions by: %s", employee.Name)
		if err := s.LogAction(userID, companyID, logMsg); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.RoleResponse{
			Message: "Role deleted successfully",
			Data: dto.RolePayload{
				ID:          role.ID,
				Name:        role.Name,
				Description: role.Description,
				Permissions: []dto.PermissionInfo{},
			},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}
