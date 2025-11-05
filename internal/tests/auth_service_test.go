package tests

import (
	"testing"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/mock"

	"firebase.google.com/go/v4/auth"
	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// ---------------------- LoginManual Table-Driven ----------------------

func TestLoginManual_TableDriven(t *testing.T) {
	authService := mocks.NewMockAuthService()

	validUser := models.Users{
		ID:              uuid.New(),
		Email:           "test@example.com",
		Password:        "",
		PasswordDefault: "passwordhcmosi",
		NeedsProfile:    false,
		Attributes:      []byte(`{"role":"admin","role_id":"00000000-0000-0000-0000-000000000000"}`),
	}
	authService.Users[validUser.Email] = validUser

	tests := []struct {
		name        string
		req         dto.LoginRequest
		expectErr   bool
		expectEmail string
	}{
		{
			name: "Login success with default password",
			req: dto.LoginRequest{
				Email:    "test@example.com",
				Password: "passwordhcmosi",
			},
			expectErr:   false,
			expectEmail: "test@example.com",
		},
		{
			name: "Login fail wrong password",
			req: dto.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			expectErr: true,
		},
		{
			name: "Login fail email not found",
			req: dto.LoginRequest{
				Email:    "unknown@example.com",
				Password: "123456",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := authService.LoginManual(tt.req)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.expectEmail, resp.Data.Email)
			}
		})
	}
}

// ---------------------- HandleOAuthLogin Table-Driven ----------------------

func TestHandleOAuthLogin_TableDriven(t *testing.T) {
	authService := mocks.NewMockAuthService()
	enforcer, _ := casbin.NewEnforcer("", "")

	tests := []struct {
		name      string
		token     *auth.Token
		expectErr bool
		expectEmail string
		isNew     bool
	}{
		{
			name: "OAuth login new user",
			token: &auth.Token{
				UID: "uid-new",
				Claims: map[string]interface{}{"email": "newuser@example.com"},
			},
			expectErr: false,
			expectEmail: "newuser@example.com",
			isNew: true,
		},
		{
			name: "OAuth login existing user",
			token: &auth.Token{
				UID: "uid-existing",
				Claims: map[string]interface{}{"email": "existinguser@example.com"},
			},
			expectErr: false,
			expectEmail: "existinguser@example.com",
			isNew: false,
		},
		{
			name: "OAuth login missing email",
			token: &auth.Token{
				UID: "uid-noemail",
				Claims: map[string]interface{}{},
			},
			expectErr: true,
		},
	}

	// Setup existing user in mock
	existingUser := models.Users{
		ID: uuid.New(),
		Email: "existinguser@example.com",
		PasswordDefault: "password123",
		NeedsProfile: false,
		Attributes: []byte(`{"role":"user","role_id":"00000000-0000-0000-0000-000000000000"}`),
	}
	authService.Users["existinguser@example.com"] = existingUser

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := authService.HandleOAuthLogin(tt.token, enforcer)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectEmail, result["email"])
				if tt.isNew {
					assert.Equal(t, true, result["isNew"])
				}
			}
		})
	}
}

// ---------------------- Logout Table-Driven ----------------------

func TestLogout_TableDriven(t *testing.T) {
	authService := mocks.NewMockAuthService()

	tests := []struct {
		name      string
		token     string
		expectErr bool
	}{
		{
			name: "Logout success",
			token: "valid.token",
			expectErr: false,
		},
		{
			name: "Logout invalid token",
			token: "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := authService.Logout(tt.token)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
