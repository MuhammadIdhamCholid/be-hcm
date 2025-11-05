package tests

import (
	"testing"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/mock"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)


func TestCompleteProfile_TableDriven(t *testing.T) {
	service := mocks.NewMockCompleteProfileService()
	enforcer, _ := casbin.NewEnforcer("", "")

	// setup user
	userID := uuid.New().String()
	service.Users[userID] = models.Users{
		ID:    uuid.MustParse(userID),
		Email: "user@example.com",
		NeedsProfile: true,
	}

	tests := []struct{
		name string
		userID string
		req dto.CompleteProfileRequest
		expectErr bool
	}{
		{
			name: "Complete profile success",
			userID: userID,
			req: dto.CompleteProfileRequest{
				Name: "John Doe",
				CompanyName: "ACME Corp",
				PhoneNumber: "08123456789",
			},
			expectErr: false,
		},
		{
			name: "User not found",
			userID: "non-existent-id",
			req: dto.CompleteProfileRequest{
				Name: "Jane Doe",
				CompanyName: "XYZ Ltd",
				PhoneNumber: "081987654321",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.CompleteProfile(tt.userID, tt.req, enforcer)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.req.Name, resp.Data.Name)
				assert.Equal(t, tt.req.CompanyName, resp.Data.CompanyName)
			}
		})
	}
}
