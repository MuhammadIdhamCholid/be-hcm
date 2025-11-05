package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/handler/role_permissions"
	"hcmosi-backend/internal/middleware"
	"hcmosi-backend/internal/mock"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestUpdateRoleHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewMockRoleService()
	roleHandler := &handlers.RoleHandler{RoleService: mockService}

	userID := uuid.New()
	companyID := uuid.New()
	roleID := uuid.New()

	// seed role
	mockService.Roles[roleID] = dto.RolePayload{
		ID:          roleID,
		Name:        "OldRole",
		Description: "Old role",
		Permissions: []dto.PermissionInfo{},
	}

	tests := []struct {
		name           string
		roleIDParam    string
		payload        dto.RoleRequest
		overrideUserID string
		expectedCode   int
	}{
		{
			name:        "success update",
			roleIDParam: roleID.String(),
			payload: dto.RoleRequest{
				Name:          "UpdatedRole",
				Description:   "Updated description",
				PermissionIDs: []uuid.UUID{uuid.New()},
			},
			overrideUserID: userID.String(),
			expectedCode:   http.StatusOK,
		},
		{
			name:        "invalid roleID param",
			roleIDParam: "invalid-uuid",
			payload: dto.RoleRequest{
				Name:          "SomeRole",
				Description:   "Desc",
				PermissionIDs: []uuid.UUID{uuid.New()},
			},
			overrideUserID: userID.String(),
			expectedCode:   http.StatusBadRequest,
		},
		{
			name:        "role not found",
			roleIDParam: uuid.New().String(),
			payload: dto.RoleRequest{
				Name:          "NotFoundRole",
				Description:   "Desc",
				PermissionIDs: []uuid.UUID{uuid.New()},
			},
			overrideUserID: userID.String(),
			expectedCode:   http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// fake JSON body
			body, _ := json.Marshal(tt.payload)
			c.Request = httptest.NewRequest(http.MethodPut, "/roles/"+tt.roleIDParam, bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")

			// set params
			c.Params = gin.Params{{Key: "id", Value: tt.roleIDParam}}

			// inject fake middleware values
			c.Set(middleware.CtxUserIDKey, tt.overrideUserID)
			c.Set(middleware.CtxCompanyIDKey, companyID.String())

			// call handler
			roleHandler.UpdateRoleHandler(c)

			if w.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d, body=%s", tt.expectedCode, w.Code, w.Body.String())
			} else {
				t.Logf("response: %s", w.Body.String())
			}
		})
	}
}

func TestDeleteRoleHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewMockRoleService()
	roleHandler := &handlers.RoleHandler{RoleService: mockService}

	companyID := uuid.New()
	roleID := uuid.New()

	// seed role
	mockService.Roles[roleID] = dto.RolePayload{
		ID:          roleID,
		Name:        "ToBeDeleted",
		Description: "temporary role",
		Permissions: []dto.PermissionInfo{},
	}

	tests := []struct {
		name         string
		roleIDParam  string
		expectedCode int
	}{
		{
			name:         "success delete",
			roleIDParam:  roleID.String(),
			expectedCode: http.StatusOK,
		},
		{
			name:         "invalid roleID param",
			roleIDParam:  "invalid-uuid",
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "role not found",
			roleIDParam:  uuid.New().String(),
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Request = httptest.NewRequest(http.MethodDelete, "/roles/"+tt.roleIDParam, nil)
			c.Params = gin.Params{{Key: "id", Value: tt.roleIDParam}}

			// inject fake middleware values
			c.Set(middleware.CtxCompanyIDKey, companyID.String())
			c.Set(middleware.CtxUserIDKey, uuid.New().String()) // ⬅️ penting

			roleHandler.DeleteRoleHandler(c)

			if w.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d, body=%s", tt.expectedCode, w.Code, w.Body.String())
			} else {
				t.Logf("response: %s", w.Body.String())
			}
		})
	}
}

func TestGetAllRolesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewMockRoleService()
	roleHandler := &handlers.RoleHandler{RoleService: mockService}

	companyID := uuid.New()

	// seed roles
	role1 := dto.RolePayload{ID: uuid.New(), Name: "RoleOne", Description: "desc1"}
	role2 := dto.RolePayload{ID: uuid.New(), Name: "RoleTwo", Description: "desc2"}
	mockService.Roles[role1.ID] = role1
	mockService.Roles[role2.ID] = role2

	tests := []struct {
		name         string
		companyIDVal string
		expectedCode int
	}{
		{
			name:         "success fetch roles",
			companyIDVal: companyID.String(),
			expectedCode: http.StatusOK,
		},
		{
			name:         "invalid companyID",
			companyIDVal: "invalid-uuid",
			expectedCode: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// inject fake middleware values
			c.Set(middleware.CtxCompanyIDKey, tt.companyIDVal)

			c.Request = httptest.NewRequest(http.MethodGet, "/roles", nil)

			roleHandler.GetAllRolesHandler(c)

			if w.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d, body=%s", tt.expectedCode, w.Code, w.Body.String())
			} else {
				// cek apakah response bisa di-unmarshal
				if w.Code == http.StatusOK {
					var resp map[string]interface{}
					if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
						t.Errorf("response is not valid JSON: %v", err)
					}
				}
				t.Logf("response: %s", w.Body.String())
			}
		})
	}
}

func TestGetAllPermissionsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewMockRoleService()
	roleHandler := &handlers.RoleHandler{RoleService: mockService}

	companyID := uuid.New()

	// seed permissions
	permission1 := dto.PermissionPayload{ID: uuid.New(), Name: "PermissionOne", Action: "read", Resource: "users"}
	permission2 := dto.PermissionPayload{ID: uuid.New(), Name: "PermissionTwo", Action: "write", Resource: "users"}
	mockService.Permissions[permission1.ID] = permission1
	mockService.Permissions[permission2.ID] = permission2

	tests := []struct {
		name         string
		companyIDVal string
		expectedCode int
	}{
		{
			name:         "success fetch permissions",
			companyIDVal: companyID.String(),
			expectedCode: http.StatusOK,
		},
		{
			name:         "invalid companyID",
			companyIDVal: "invalid-uuid",
			expectedCode: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			// inject fake middleware values
			c.Set(middleware.CtxCompanyIDKey, tt.companyIDVal)

			c.Request = httptest.NewRequest(http.MethodGet, "/permissions", nil)

			roleHandler.GetAllPermissionsHandler(c)

			if w.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d, body=%s", tt.expectedCode, w.Code, w.Body.String())
			} else {
				// cek apakah response bisa di-unmarshal
				if w.Code == http.StatusOK {
					var resp map[string]interface{}
					if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
						t.Errorf("response is not valid JSON: %v", err)
					}
				}
				t.Logf("response: %s", w.Body.String())
			}
		})
	}
}

func TestSearchRolesHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewMockRoleService()
	roleHandler := &handlers.RoleHandler{RoleService: mockService}

	companyID := uuid.New()

	// seed roles
	role1 := dto.RolePayload{ID: uuid.New(), Name: "HRD Manager", Description: "HR Dept"}
	role2 := dto.RolePayload{ID: uuid.New(), Name: "Finance Staff", Description: "Finance Dept"}
	mockService.Roles[role1.ID] = role1
	mockService.Roles[role2.ID] = role2

	tests := []struct {
		name         string
		companyIDVal string
		query        string
		expectedCode int
		expectedSize int
	}{
		{
			name:         "success search HRD",
			companyIDVal: companyID.String(),
			query:        "?q=HRD",
			expectedCode: http.StatusOK,
			expectedSize: 1,
		},
		{
			name:         "success search Finance",
			companyIDVal: companyID.String(),
			query:        "?q=Finance",
			expectedCode: http.StatusOK,
			expectedSize: 1,
		},
		{
			name:         "invalid companyID",
			companyIDVal: "invalid-uuid",
			query:        "?q=HRD",
			expectedCode: http.StatusUnauthorized,
			expectedSize: 0,
		},
		{
			name:         "empty query returns all",
			companyIDVal: companyID.String(),
			query:        "",
			expectedCode: http.StatusOK,
			expectedSize: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			c.Set(middleware.CtxCompanyIDKey, tt.companyIDVal)
			c.Request = httptest.NewRequest(http.MethodGet, "/roles/search"+tt.query, nil)

			roleHandler.SearchRolesHandler(c)

			if w.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d, body=%s", tt.expectedCode, w.Code, w.Body.String())
			} else if w.Code == http.StatusOK {
				var resp map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
					t.Fatalf("invalid JSON response: %v", err)
				}
				rolesData := resp["data"].([]interface{})
				if len(rolesData) != tt.expectedSize {
					t.Errorf("expected %d roles, got %d", tt.expectedSize, len(rolesData))
				}
			}
			t.Logf("response: %s", strings.TrimSpace(w.Body.String()))
		})
	}
}
