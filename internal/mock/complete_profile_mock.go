package mocks

import (
	"errors"

	"github.com/google/uuid"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"github.com/casbin/casbin/v2"
)

// MockCompleteProfileService implements CompleteProfileServiceInterface
type MockCompleteProfileService struct {
	Users    map[string]models.Users // simpan user by ID
	Companies map[string]models.Company
}

// Constructor
func NewMockCompleteProfileService() *MockCompleteProfileService {
	return &MockCompleteProfileService{
		Users:     make(map[string]models.Users),
		Companies: make(map[string]models.Company),
	}
}

// ----------------- Mock Methods -----------------

func (m *MockCompleteProfileService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	user, ok := m.Users[userID.String()]
	if !ok {
		return errors.New("cannot log action: user not found")
	}
	_ = user // dummy, tidak perlu simpan log
	return nil
}

func (m *MockCompleteProfileService) CompleteProfile(userID string, req dto.CompleteProfileRequest, enforcer *casbin.Enforcer) (*dto.CompleteProfileResponse, error) {
	user, ok := m.Users[userID]
	if !ok {
		return nil, errors.New("user not found")
	}

	// dummy company
	companyID := uuid.New()
	company := models.Company{
		ID:   companyID,
		Name: req.CompanyName,
	}
	m.Companies[companyID.String()] = company

	// update user
	user.NeedsProfile = false
	user.CompanyID = &company.ID
	user.Attributes = []byte(`{"role":"admin","role_id":"00000000-0000-0000-0000-000000000000"}`)
	m.Users[userID] = user

	// dummy Casbin policies
	if enforcer != nil {
		roleKey := "role:admin_" + company.ID.String()
		userKey := "user:" + user.ID.String()
		_, _ = enforcer.AddPolicy(roleKey, "company:"+company.ID.String(), "*", "*")
		_, _ = enforcer.AddGroupingPolicy(userKey, roleKey, "company:"+company.ID.String())
	}

	// dummy JWT
	token := "mocked-jwt-token"

	return &dto.CompleteProfileResponse{
		Message:     "Profile completed successfully",
		AccessToken: token,
		Data: dto.CompleteProfilePayload{
			UserID:      user.ID.String(),
			Name:        req.Name,
			Email:       user.Email,
			PhoneNumber: req.PhoneNumber,
			CompanyName: company.Name,
			Role:        "admin",
		},
	}, nil
}
