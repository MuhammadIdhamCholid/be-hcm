package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"log"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RolePermissionServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error

	CreateRoleWithPermission(userID, employeeID, companyProfileID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error)
	UpdateRoleWithPermission(userID, employeeID, companyProfileID, roleID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error)
	DeleteRoleWithPermission(userID, employeeID, companyProfileID, roleID uuid.UUID, ipAddress string) error

	DetailRoleAndPermission(ctx context.Context, companyProfileID, roleID uuid.UUID) (*dto.RolePermissionPayload, error)
	DataRoleAndPermission(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataRoleAndPermission, error)
	DataPermission(ctx context.Context, companyProfileID uuid.UUID) ([]dto.PermissionGroup, error)
}

type RoleAndPermissionService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewRoleAndPermissionService(db *gorm.DB, enforcer *casbin.Enforcer) RolePermissionServiceInterface {
	return &RoleAndPermissionService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *RoleAndPermissionService) LogAction(tx *gorm.DB, userID, companyProfileID uuid.UUID, action, ipAddress string) error {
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
		CompanyProfileID: &companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *RoleAndPermissionService) CreateRoleWithPermission(userID, employeeID, companyProfileID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {

	var resp *dto.RolePermissionPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if req.Name == "" {
			return fmt.Errorf("role name is required")
		}
		if len(req.PermissionsIDs) == 0 {
			return fmt.Errorf("at least one permission is required")
		}

		var existing models.Role
		if err := tx.Where("name = ? AND company_profile_id = ?", req.Name, companyProfileID).First(&existing).Error; err == nil {
			return fmt.Errorf("role with the same name already exists")
		}

		role := models.Role{
			ID:               uuid.New(),
			Name:             req.Name,
			Description:      req.Description,
			CompanyProfileID: companyProfileID,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
		if err := tx.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}

		var permissionUUIDs []uuid.UUID
		for _, idStr := range req.PermissionsIDs {
			uid, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid permission ID format: %s", idStr)
			}
			permissionUUIDs = append(permissionUUIDs, uid)
		}

		var permissions []models.Permission
		if err := tx.
			Where("id IN ? AND company_profile_id = ?", permissionUUIDs, companyProfileID).
			Find(&permissions).Error; err != nil {
			return fmt.Errorf("failed to find permissions: %w", err)
		}

		if len(permissions) == 0 {
			log.Printf("No permissions found for IDs: %+v (company: %s)", permissionUUIDs, companyProfileID)
			return fmt.Errorf("at least one permission is required")
		}
		if len(permissions) != len(permissionUUIDs) {
			log.Printf("Some permissions not found. Expected %d, found %d", len(permissionUUIDs), len(permissions))
			return fmt.Errorf("some permissions were not found for this company")
		}

		if err := tx.Model(&role).Association("Permissions").Replace(&permissions); err != nil {
			return fmt.Errorf("failed to assign permissions to role: %w", err)
		}

		domain := fmt.Sprintf("company:%s", companyProfileID)
		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)

		for _, p := range permissions {
			if _, err := s.Enforcer.AddPolicy(roleKey, domain, p.Resource, p.Action); err != nil {
				log.Printf("[WARN] Failed to add policy for role %s: %v", roleKey, err)
			}
		}
		_ = s.Enforcer.SavePolicy()

		if err := s.LogAction(tx, userID, companyProfileID, "create role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var permInfos []dto.PermissionInfo
		for _, p := range permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RolePermissionPayload{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			Permissions: permInfos,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *RoleAndPermissionService) UpdateRoleWithPermission(userID, employeeID, companyProfileID, roleID uuid.UUID, req dto.RolePermissionRequest, ipAddress string) (*dto.RolePermissionPayload, error) {

	var resp *dto.RolePermissionPayload

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).First(&role).Error; err != nil {
			return fmt.Errorf("role not found or does not belong to this company")
		}

		if req.Name == "" {
			return fmt.Errorf("role name is required")
		}
		if len(req.PermissionsIDs) == 0 {
			return fmt.Errorf("at least one permission is required")
		}

		role.Name = req.Name
		role.Description = req.Description
		role.UpdatedAt = time.Now()

		if err := tx.Save(&role).Error; err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}

		var permissionUUIDs []uuid.UUID
		for _, idStr := range req.PermissionsIDs {
			uid, err := uuid.Parse(idStr)
			if err != nil {
				return fmt.Errorf("invalid permission ID format: %s", idStr)
			}
			permissionUUIDs = append(permissionUUIDs, uid)
		}

		var permissions []models.Permission
		if err := tx.
			Where("id IN ? AND company_profile_id = ?", permissionUUIDs, companyProfileID).
			Find(&permissions).Error; err != nil {
			return fmt.Errorf("failed to find permissions: %w", err)
		}

		if len(permissions) == 0 {
			log.Printf("⚠️ No permissions found for IDs: %+v (company: %s)", permissionUUIDs, companyProfileID)
			return fmt.Errorf("at least one permission is required")
		}
		if len(permissions) != len(permissionUUIDs) {
			log.Printf("⚠️ Some permissions not found. Expected %d, found %d", len(permissionUUIDs), len(permissions))
			return fmt.Errorf("some permissions were not found for this company")
		}

		if err := tx.Model(&role).Association("Permissions").Replace(&permissions); err != nil {
			return fmt.Errorf("failed to replace permissions: %w", err)
		}

		domain := fmt.Sprintf("company:%s", companyProfileID)
		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)

		s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain)
		for _, p := range permissions {
			if _, err := s.Enforcer.AddPolicy(roleKey, domain, p.Resource, p.Action); err != nil {
				log.Printf("[WARN] Failed to add updated policy for role %s: %v", roleKey, err)
			}
		}
		_ = s.Enforcer.SavePolicy()

		if err := s.LogAction(tx, userID, companyProfileID, "update role with permissions", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		var permInfos []dto.PermissionInfo
		for _, p := range permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		resp = &dto.RolePermissionPayload{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			Permissions: permInfos,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *RoleAndPermissionService) DeleteRoleWithPermission(userID, employeeID, companyProfileID, roleID uuid.UUID, ipAddress string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Preload("Permissions").Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).First(&role).Error; err != nil {
			return fmt.Errorf("role not found or does not belong to this company")
		}

		if err := tx.Model(&role).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("failed to clear role permissions: %w", err)
		}

		domain := fmt.Sprintf("company:%s", companyProfileID)
		roleKey := fmt.Sprintf("role:%s_%s", role.Name, companyProfileID)
		s.Enforcer.RemoveFilteredPolicy(0, roleKey, domain)
		_ = s.Enforcer.SavePolicy()

		if err := tx.Delete(&role).Error; err != nil {
			return fmt.Errorf("failed to delete role: %w", err)
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", userID, companyProfileID).First(&employee).Error; err == nil {
			if err := s.LogAction(tx, userID, companyProfileID, "delete role with permissions", ipAddress); err != nil {
				log.Printf("[WARN] Failed to log action for delete role: %v", err)
			}
		}

		return nil
	})
}

func (s *RoleAndPermissionService) DetailRoleAndPermission(ctx context.Context, companyProfileID, roleID uuid.UUID) (*dto.RolePermissionPayload, error) {
	var role models.Role

	if err := s.DB.WithContext(ctx).
		Preload("Permissions").
		Where("id = ? AND company_profile_id = ?", roleID, companyProfileID).
		First(&role).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("role not found")
		}
		return nil, fmt.Errorf("failed to fetch role: %w", err)
	}

	rolePayload := dto.RolePermissionPayload{
		ID:          role.ID.String(),
		Name:        role.Name,
		Description: role.Description,
		Permissions: make([]dto.PermissionInfo, 0, len(role.Permissions)),
	}

	for _, perm := range role.Permissions {
		rolePayload.Permissions = append(rolePayload.Permissions, dto.PermissionInfo{
			ID:       perm.ID.String(),
			Name:     perm.Name,
			Action:   perm.Action,
			Resource: perm.Resource,
		})
	}

	return &rolePayload, nil
}

func (s *RoleAndPermissionService) DataRoleAndPermission(ctx context.Context, companyProfileID uuid.UUID) (*dto.DataRoleAndPermission, error) {
	var roles []models.Role

	if err := s.DB.WithContext(ctx).
		Preload("Permissions").
		Where("company_profile_id = ?", companyProfileID).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch roles: %w", err)
	}

	if len(roles) == 0 {
		return &dto.DataRoleAndPermission{
			Count: 0,
			Data:  []dto.RolePermissionPayload{},
		}, nil
	}

	rolePayloads := make([]dto.RolePermissionPayload, 0, len(roles))
	for _, r := range roles {
		permInfos := make([]dto.PermissionInfo, 0, len(r.Permissions))
		for _, p := range r.Permissions {
			permInfos = append(permInfos, dto.PermissionInfo{
				ID:       p.ID.String(),
				Name:     p.Name,
				Action:   p.Action,
				Resource: p.Resource,
			})
		}

		rolePayloads = append(rolePayloads, dto.RolePermissionPayload{
			ID:          r.ID.String(),
			Name:        r.Name,
			Description: r.Description,
			Permissions: permInfos,
		})
	}

	return &dto.DataRoleAndPermission{
		Count: len(rolePayloads),
		Data:  rolePayloads,
	}, nil
}

func (s *RoleAndPermissionService) DataPermission(ctx context.Context, companyProfileID uuid.UUID) ([]dto.PermissionGroup, error) {
	var permissions []models.Permission
	var PermissionGroupMap = map[string]string{
		"employee-management":        "Employee Management",
		"department-management":      "Department Management",
		"role-permission-management": "Role and Permission Management",
		"company-management":         "Company Management",
		"attendance-management":      "Attendance Management",
		"work-leave-management":      "Work Leave Management",
		"attendance":                 "Attendance",
		"work-leave":                 "Work Leave",
		"notification":               "Notification",
		"work-plan":                  "Work Plan and Work Task",
		"dashboard":                  "Dashboard",
	}
	if err := s.DB.WithContext(ctx).
		Where("company_profile_id = ?", companyProfileID).
		Order("resource, action").
		Find(&permissions).Error; err != nil {
		return nil, err
	}

	grouped := map[string][]models.Permission{}
	for _, p := range permissions {
		groupName := PermissionGroupMap[p.Resource]
		if groupName == "" {
			groupName = "Admin"
		}
		grouped[groupName] = append(grouped[groupName], p)
	}

	var result []dto.PermissionGroup
	for name, perms := range grouped {
		result = append(result, dto.PermissionGroup{
			GroupName:   name,
			Permissions: perms,
		})
	}

	return result, nil
}
