package mocks

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/dto"
	"github.com/casbin/casbin/v2"
	"firebase.google.com/go/v4/auth"
)

// MockAuthService implements AuthServiceInterface
type MockAuthService struct {
	Users map[string]models.Users // simpan user by email
}

// Constructor
func NewMockAuthService() *MockAuthService {
	return &MockAuthService{
		Users: make(map[string]models.Users),
	}
}

// ----------------- Mock Methods -----------------

func (m *MockAuthService) LogAction(userID uuid.UUID, companyID uuid.UUID, action string) error {
	return nil
}

func (m *MockAuthService) VerifyFirebaseIDToken(idToken string) (*auth.Token, error) {
	// dummy: return token with UID
	return &auth.Token{UID: "mocked-uid"}, nil
}

func (m *MockAuthService) FindOrCreateUser(token *auth.Token) (*models.Users, bool, error) {
	// ambil email dari token claims
	emailClaim, ok := token.Claims["email"].(string)
	if !ok || emailClaim == "" {
		// fallback: gunakan UID@example.com
		emailClaim = token.UID + "@example.com"
	}

	// cek user sudah ada
	user, exists := m.Users[emailClaim]
	if exists {
		return &user, false, nil
	}

	// buat user baru
	newUser := models.Users{
		ID:              uuid.New(),
		Email:           emailClaim,
		Password:        "",
		PasswordDefault: "password123",
		NeedsProfile:    true,
		Attributes:      []byte(`{"role":"user","role_id":"00000000-0000-0000-0000-000000000000"}`),
		CreatedAt:       time.Now(),
	}
	m.Users[emailClaim] = newUser
	return &newUser, true, nil
}

func (m *MockAuthService) HandleOAuthLogin(token *auth.Token, enforcer *casbin.Enforcer) (map[string]interface{}, error) {
	// pakai email dari token claims
	emailClaim, ok := token.Claims["email"].(string)
	if !ok || emailClaim == "" {
		return nil, errors.New("firebase token missing email")
	}

	user, isNew, err := m.FindOrCreateUser(token)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"role":    "user",
		"isNew":   isNew,
	}, nil
}

func (m *MockAuthService) LoginManual(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, ok := m.Users[req.Email]
	if !ok {
		return nil, errors.New("invalid email or password")
	}

	passwordMatch := req.Password == user.Password || req.Password == user.PasswordDefault
	if !passwordMatch {
		return nil, errors.New("invalid email or password")
	}

	// dummy generate JWT
	return &dto.LoginResponse{
		IsNew:        user.NeedsProfile,
		NeedsProfile: user.NeedsProfile,
		Data: dto.UserPayload{
			UserID:       user.ID,
			Email:        user.Email,
			Role:         "user",
			RoleID:       "00000000-0000-0000-0000-000000000000",
			CompanyID:    "00000000-0000-0000-0000-000000000000",
			IsVerified:   true,
		},
	}, nil
}

func (m *MockAuthService) Logout(tokenStr string) error {
	if tokenStr == "" {
		return errors.New("invalid token")
	}
	// dummy: token valid selalu sukses logout
	return nil
}
