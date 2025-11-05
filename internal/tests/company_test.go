package tests

import (
	// "bytes"
	// "encoding/json"
	// "hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/handler/company"
	"hcmosi-backend/internal/middleware"
	// "hcmosi-backend/internal/mock"
	// "net/http"
	// "net/http/httptest"
	// "testing"
	// "time"

	"github.com/gin-gonic/gin"
	// "github.com/google/uuid"
	// "github.com/stretchr/testify/assert"
)

func SetupRouter(handler *handlers.CompanyHandler, userID, companyID string) *gin.Engine {
    r := gin.Default()
    r.PUT("/api/company", func(c *gin.Context) {
        c.Set(middleware.CtxUserIDKey, userID)
        c.Set(middleware.CtxCompanyIDKey, companyID)
        handler.UpdateCompanyHandler(c)
    })
    return r
}

// func TestUpdateCompanyHandler(t *testing.T) {
// 	tests := []struct {
// 		name           string
// 		setupService   func() *mocks.MockCompanyService
// 		userID         string
// 		companyID      string
// 		body           []byte
// 		expectedStatus int
// 		validate       func(t *testing.T, body []byte)
// 	}{
// 		{
// 			name: "success update company",
// 			setupService: func() *mocks.MockCompanyService {
// 				mockSvc := mocks.NewMockCompanyService()
// 				companyID := uuid.New()
// 				mockSvc.Companies[companyID] = dto.CompanyResponse{
// 					ID:          companyID,
// 					Name:        "Old Company",
// 					PhoneNumber: "08123456789",
// 					Address:     "Jakarta",
// 					CreatedAt:   time.Now(),
// 					UpdatedAt:   time.Now(),
// 				}
// 				return mockSvc
// 			},
// 			userID:    uuid.New().String(),
// 			companyID: "", // will be set in runtime
// 			body: func() []byte {
// 				newName := "New Company"
// 				b, _ := json.Marshal(dto.UpdateCompanyRequest{Name: &newName})
// 				return b
// 			}(),
// 			expectedStatus: http.StatusOK,
// 			validate: func(t *testing.T, body []byte) {
// 				var resp dto.CompanyResponse
// 				err := json.Unmarshal(body, &resp)
// 				assert.NoError(t, err)
// 				assert.Equal(t, "New Company", resp.Name)
// 			},
// 		},
// 		{
// 			name: "invalid JSON",
// 			setupService: func() *mocks.MockCompanyService {
// 				return mocks.NewMockCompanyService()
// 			},
// 			userID:         uuid.New().String(),
// 			companyID:      uuid.New().String(),
// 			body:           []byte("{invalid json}"),
// 			expectedStatus: http.StatusBadRequest,
// 			validate:       nil,
// 		},
// 		{
// 			name: "missing user/company ID",
// 			setupService: func() *mocks.MockCompanyService {
// 				return mocks.NewMockCompanyService()
// 			},
// 			userID:         "", // tidak ada user
// 			companyID:      "", // tidak ada company
// 			body:           []byte(`{}`),
// 			expectedStatus: http.StatusUnauthorized,
// 			validate:       nil,
// 		},
// 		{
// 			name: "service error",
// 			setupService: func() *mocks.MockCompanyService {
// 				mockSvc := mocks.NewMockCompanyService()
// 				mockSvc.ForceError = assert.AnError
// 				return mockSvc
// 			},
// 			userID:         uuid.New().String(),
// 			companyID:      uuid.New().String(),
// 			body:           []byte(`{}`),
// 			expectedStatus: http.StatusInternalServerError,
// 			validate:       nil,
// 		},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			mockSvc := tt.setupService()

// 			var companyID string
// 			if tt.name == "success update company" {
// 				for id := range mockSvc.Companies {
// 					companyID = id.String()
// 				}
// 			} else {
// 				companyID = tt.companyID
// 			}

// 			h := handlers.NewCompanyHandler(mockSvc)
// 			router := setupRouter(h, tt.userID, companyID)

// 			w := httptest.NewRecorder()
// 			req, _ := http.NewRequest("PUT", "/api/company", bytes.NewBuffer(tt.body))
// 			req.Header.Set("Content-Type", "application/json")

// 			router.ServeHTTP(w, req)

// 			assert.Equal(t, tt.expectedStatus, w.Code)
// 			if tt.validate != nil {
// 				tt.validate(t, w.Body.Bytes())
// 			}
// 		})
// 	}
// }
