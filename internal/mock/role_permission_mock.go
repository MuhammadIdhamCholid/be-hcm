package mocks

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"hcmosi-backend/internal/dto"
)

// MockRoleService implements RoleServiceInterface
type MockRoleService struct {
	Roles map[uuid.UUID]dto.RolePayload
	Permissions map[uuid.UUID]dto.PermissionPayload
}

// Constructor
func NewMockRoleService() *MockRoleService {
	return &MockRoleService{
		Roles: make(map[uuid.UUID]dto.RolePayload),
		Permissions: make(map[uuid.UUID]dto.PermissionPayload),
	}
}

// ----------------- Mock Methods -----------------

func (m *MockRoleService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	// dummy log, selalu sukses
	return nil
}

func (m *MockRoleService) SearchRoles(companyID uuid.UUID, keyword string) ([]dto.RolePayload, error) {
	var result []dto.RolePayload
	for _, r := range m.Roles {
		if strings.Contains(strings.ToLower(r.Name), strings.ToLower(keyword)) {
			result = append(result, r)
		}
	}
	return result, nil
}

func (m *MockRoleService) GetAllPermissions(companyID uuid.UUID) ([]dto.PermissionPayload, error) {
	var result []dto.PermissionPayload
	for _, p := range m.Permissions {
		result = append(result, p)
	}
	return result, nil
}

func (m *MockRoleService) GetAllRoles(companyID uuid.UUID) ([]dto.RolePayload, error) {
	var result []dto.RolePayload
	for _, r := range m.Roles {
		result = append(result, r)
	}
	return result, nil
}

func (m *MockRoleService) CreateRoleWithPermissions(userID uuid.UUID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error) {
	newID := uuid.New()

	var perms []dto.PermissionInfo
	for _, pid := range req.PermissionIDs {
		perms = append(perms, dto.PermissionInfo{
			ID:       pid.String(),
			Name:     "MockPermission",
			Action:   "read",
			Resource: "mock_resource",
		})
	}

	newRole := dto.RolePayload{
		ID:          newID,
		Name:        req.Name,
		Description: req.Description,
		Permissions: perms,
	}

	m.Roles[newID] = newRole

	return &dto.RoleResponse{
		Message: "success",
		Data:    newRole,
	}, nil
}

func (m *MockRoleService) UpdateRoleWithPermissions(roleID, userID, companyID uuid.UUID, req dto.RoleRequest) (*dto.RoleResponse, error) {
	role, exists := m.Roles[roleID]
	if !exists {
		return nil, errors.New("role not found")
	}

	role.Name = req.Name
	role.Description = req.Description

	var perms []dto.PermissionInfo
	for _, pid := range req.PermissionIDs {
		perms = append(perms, dto.PermissionInfo{
			ID:       pid.String(),
			Name:     "MockPermissionUpdated",
			Action:   "write",
			Resource: "mock_resource",
		})
	}
	role.Permissions = perms

	m.Roles[roleID] = role

	return &dto.RoleResponse{
		Message: "success",
		Data:    role,
	}, nil
}

func (m *MockRoleService) DeleteRole(userID,roleID, companyID uuid.UUID) (*dto.RoleResponse, error) {
	role, exists := m.Roles[roleID]
	if !exists {
		return nil, errors.New("role not found")
	}

	delete(m.Roles, roleID)

	return &dto.RoleResponse{
		Message: "success",
		Data:    role,
	}, nil
}
