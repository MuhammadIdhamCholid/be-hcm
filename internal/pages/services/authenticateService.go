package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"log"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error
	VerifyFirebaseIDToken(idToken string) (*auth.Token, error)
	FindOrCreateUser(firebaseToken *auth.Token) (*models.User, bool, error)
	HandleOAuthLogin(firebaseToken *auth.Token, enforcer *casbin.Enforcer, ipAddress string) (*dto.LoginResponse, error)
	VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.VerifyOTPResponse, error)
	ResendOTP(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error)
	LoginManual(req dto.LoginRequest, ipAddress string) (*dto.LoginResponse, error)
	Logout(tokenStr, ipAddress string) error
}

type AuthService struct {
	FirebaseClient *auth.Client
	RedisClient    *redis.Client
	DB             *gorm.DB
}

func NewAuthService(rc *redis.Client, fc *auth.Client, db *gorm.DB) AuthServiceInterface {
	return &AuthService{
		RedisClient:    rc,
		FirebaseClient: fc,
		DB:             db,
	}
}

const DefaultPassword = "passwordhcmosi"

func (s *AuthService) LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	var companyProfileID *uuid.UUID
	if companyID != uuid.Nil {
		companyProfileID = &companyID
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: companyProfileID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *AuthService) VerifyFirebaseIDToken(idToken string) (*auth.Token, error) {
	if idToken == "" {
		return nil, errors.New("idToken is empty")
	}

	ctx := context.Background()
	token, err := s.FirebaseClient.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify Firebase ID token: %w", err)
	}
	return token, nil
}

func (s *AuthService) FindOrCreateUser(firebaseToken *auth.Token) (*models.User, bool, error) {
	email, ok := firebaseToken.Claims["email"].(string)
	if !ok || email == "" {
		return nil, false, errors.New("firebase token missing email")
	}

	uid := firebaseToken.UID
	if uid == "" {
		return nil, false, errors.New("firebase token missing uid")
	}

	var user models.User
	isNew := false

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("email = ?", email).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user.ID = uuid.New()
			user.FirebaseUID = &uid
			user.Email = email
			user.IsVerified = false
			user.NeedsProfile = true
			user.PasswordDefault = DefaultPassword

			defaultRoleAttrs := map[string]interface{}{
				"role":    "guest",
				"role_id": uuid.Nil.String(),
			}
			attrJSON, _ := json.Marshal(defaultRoleAttrs)
			user.Attributes = attrJSON

			user.CompanyProfileID = nil
			user.CreatedAt = time.Now()
			user.UpdatedAt = time.Now()

			if err := tx.Create(&user).Error; err != nil {
				return fmt.Errorf("failed to create user: %w", err)
			}

			isNew = true
			return nil
		}

		if err != nil {
			return fmt.Errorf("database error: %w", err)
		}

		if user.FirebaseUID == nil || *user.FirebaseUID != uid {
			user.FirebaseUID = &uid
			if err := tx.Model(&user).Update("firebase_uid", uid).Error; err != nil {
				return fmt.Errorf("failed to update firebase_uid: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, false, err
	}

	return &user, isNew, nil
}

func (s *AuthService) HandleOAuthLogin(firebaseToken *auth.Token, enforcer *casbin.Enforcer, ipAddress string) (*dto.LoginResponse, error) {
	var (
		user        *models.User
		isNew       bool
		name        string
		companyID   string
		role        = "guest"
		roleID      string
		company     models.CompanyProfile
		employee    models.Employee
		companyUUID uuid.UUID
	)

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var err error

		user, isNew, err = s.FindOrCreateUser(firebaseToken)
		if err != nil {
			return fmt.Errorf("failed to find or create user: %w", err)
		}

		if _, err := utils.SendOTPToEmail(user.Email); err != nil {
			log.Printf("[WARN] gagal kirim OTP ke %s: %v", user.Email, err)
			return fmt.Errorf("failed to send otp: %w", err)
		}

		var attrs map[string]interface{}
		if err := json.Unmarshal(user.Attributes, &attrs); err != nil {
			attrs = map[string]interface{}{}
		}

		if v, ok := attrs["role"].(string); ok && v != "" {
			role = v
		}
		if v, ok := attrs["role_id"].(string); ok {
			roleID = v
		}

		if user.CompanyProfileID != nil {
			companyID = user.CompanyProfileID.String()
			companyUUID = *user.CompanyProfileID
		} else {
			companyUUID = uuid.Nil
		}

		action := "login oauth"
		if isNew {
			action = "register"
		}

		if err := s.LogAction(tx, user.ID, companyUUID, action, ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		if err := tx.Where("user_id = ?", user.ID).First(&employee).Error; err == nil && employee.FullName != "" {
			name = employee.FullName
		}

		if user.CompanyProfileID != nil {
			_ = tx.Where("id = ?", user.CompanyProfileID).First(&company).Error
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	payload := dto.UserPayload{
		UserID:     user.ID.String(),
		Name:       name,
		Email:      user.Email,
		Role:       role,
		RoleID:     roleID,
		CompanyID:  companyID,
		IsVerified: user.IsVerified,
	}

	return &dto.LoginResponse{
		IsNew:       isNew,
		RequiresOTP: true,
		Data:        payload,
	}, nil
}

func (s *AuthService) VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.VerifyOTPResponse, error) {
	ctx := context.Background()

	var (
		user       models.User
		role       = "guest"
		roleID     string
		companyID  string
		employeeID string
		name       string
		token      string
		logCompany uuid.UUID
		attrs      = map[string]interface{}{}
		redisKey   string
	)

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		redisKey = fmt.Sprintf("otp:%s", user.Email)
		storedOTP, err := s.RedisClient.Get(ctx, redisKey).Result()
		if err == redis.Nil {
			return errors.New("otp not found or expired")
		} else if err != nil {
			return fmt.Errorf("redis error: %w", err)
		}

		if storedOTP != otp {
			return errors.New("invalid otp")
		}

		if err := tx.Model(&user).Update("is_verified", true).Error; err != nil {
			return fmt.Errorf("failed update user verified: %w", err)
		}

		if len(user.Attributes) > 0 {
			_ = json.Unmarshal(user.Attributes, &attrs)
		}

		if v, ok := attrs["role"].(string); ok && v != "" {
			role = v
		}
		if v, ok := attrs["role_id"].(string); ok && v != "" {
			roleID = v
		}
		if v, ok := attrs["company_id"].(string); ok && v != "" {
			companyID = v
		}
		if v, ok := attrs["employee_id"].(string); ok && v != "" {
			employeeID = v
		}

		var employee models.Employee
		if err := tx.Where("user_id = ?", user.ID).First(&employee).Error; err == nil {
			employeeID = employee.ID.String()
			name = employee.FullName
			if employee.RoleID != uuid.Nil {
				roleID = employee.RoleID.String()
			}
			if employee.CompanyProfileID != uuid.Nil {
				companyID = employee.CompanyProfileID.String()
				logCompany = employee.CompanyProfileID
			}
		} else if user.CompanyProfileID != nil {
			logCompany = *user.CompanyProfileID
			companyID = user.CompanyProfileID.String()
		}

		token, err = utils.GenerateJWT(
			user.ID.String(),
			role,
			companyID,
			roleID,
			employeeID,
			attrs,
		)
		if err != nil {
			return fmt.Errorf("failed generate jwt: %w", err)
		}

		if err := s.LogAction(tx, user.ID, logCompany, "verify otp", ipAddress); err != nil {
			return fmt.Errorf("failed log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	_ = s.RedisClient.Del(ctx, redisKey).Err()

	return &dto.VerifyOTPResponse{
		AccessToken:  token,
		UserID:       user.ID.String(),
		Name:         name,
		Email:        user.Email,
		Role:         role,
		NeedsProfile: user.NeedsProfile,
	}, nil
}

// func (s *AuthService) VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.VerifyOTPResponse, error) {
// 	ctx := context.Background()

// 	var (
// 		user       models.User
// 		role       = "guest"
// 		roleID     string
// 		companyID  string
// 		employeeID string
// 		name       string
// 		token      string
// 		logCompany uuid.UUID
// 		attrs      = map[string]interface{}{}
// 		redisKey   string
// 	)

// 	err := s.DB.Transaction(func(tx *gorm.DB) error {
// 		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
// 			return fmt.Errorf("user not found: %w", err)
// 		}

// 		redisKey = fmt.Sprintf("otp:%s", user.Email)
// 		storedOTP, err := s.RedisClient.Get(ctx, redisKey).Result()
// 		if err == redis.Nil {
// 			return errors.New("otp not found or expired")
// 		} else if err != nil {
// 			return fmt.Errorf("redis error: %w", err)
// 		}

// 		if storedOTP != otp {
// 			return errors.New("invalid otp")
// 		}

// 		if err := tx.Model(&user).Updates(map[string]interface{}{
// 			"is_verified": true,
// 			"updated_at":  time.Now(),
// 		}).Error; err != nil {
// 			return fmt.Errorf("failed update user verified: %w", err)
// 		}

// 		if len(user.Attributes) > 0 {
// 			if err := json.Unmarshal(user.Attributes, &attrs); err != nil {
// 				attrs = map[string]interface{}{}
// 			}
// 		}

// 		if v, ok := attrs["role"].(string); ok && v != "" {
// 			role = v
// 		}
// 		if v, ok := attrs["role_id"].(string); ok && v != "" {
// 			roleID = v
// 		}
// 		if v, ok := attrs["employee_id"].(string); ok && v != "" {
// 			employeeID = v
// 		}

// 		if user.CompanyProfileID != nil {
// 			companyID = user.CompanyProfileID.String()
// 			logCompany = *user.CompanyProfileID
// 		} else {
// 			logCompany = uuid.Nil
// 		}

// 		token, err = utils.GenerateJWT(
// 			user.ID.String(),
// 			role,
// 			companyID,
// 			roleID,
// 			employeeID,
// 			attrs,
// 		)
// 		if err != nil {
// 			return fmt.Errorf("failed generate jwt: %w", err)
// 		}

// 		if err := s.LogAction(tx, user.ID, logCompany, "verify otp", ipAddress); err != nil {
// 			return fmt.Errorf("failed log action: %w", err)
// 		}

// 		if !user.NeedsProfile {
// 			var employee models.Employee
// 			if err := tx.Where("user_id = ?", user.ID).First(&employee).Error; err == nil {
// 				name = employee.FullName
// 				employeeID = employee.ID.String()
// 			}
// 		}

// 		return nil
// 	})

// 	if err != nil {
// 		return nil, err
// 	}

// 	_ = s.RedisClient.Del(ctx, redisKey).Err()

// 	return &dto.VerifyOTPResponse{
// 		AccessToken:  token,
// 		UserID:       user.ID.String(),
// 		Name:         name,
// 		Email:        user.Email,
// 		Role:         role,
// 		NeedsProfile: user.NeedsProfile,
// 	}, nil
// }

func (s *AuthService) ResendOTP(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error) {
	var user models.User

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).
			First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		if user.IsVerified {
			return errors.New("user already verified, otp resend not allowed")
		}

		if _, err := utils.SendOTPToEmail(user.Email); err != nil {
			return fmt.Errorf("failed to send otp: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		if err := s.LogAction(tx, user.ID, companyID, "resend otp", ipAddress); err != nil {
			return fmt.Errorf("failed to log resend otp: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &dto.ResendOTPResponse{
		Message: "OTP resent successfully",
	}, nil
}

func (s *AuthService) LoginManual(req dto.LoginRequest, ipAddress string) (*dto.LoginResponse, error) {
	var (
		user     models.User
		employee models.Employee
		name     string
	)

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("email = ?", req.Email).
			First(&user).Error; err != nil {
			return fmt.Errorf("invalid email or password")
		}

		isValid := (user.Password != "" && req.Password == user.Password) ||
			(user.PasswordDefault != "" && req.Password == user.PasswordDefault)
		if !isValid {
			return fmt.Errorf("invalid email or password")
		}

		if !user.IsVerified {
			if err := tx.Model(&user).Update("is_verified", true).Error; err != nil {
				return fmt.Errorf("failed to update verification: %w", err)
			}
			user.IsVerified = true
		}

		if _, err := utils.SendOTPToEmail(user.Email); err != nil {
			return fmt.Errorf("failed to send otp: %w", err)
		}

		if err := tx.Preload("Role").
			Where("user_id = ?", user.ID).
			First(&employee).Error; err == nil {
			name = employee.FullName
		}

		logCompanyID := uuid.Nil
		if user.CompanyProfileID != nil {
			logCompanyID = *user.CompanyProfileID
		}
		if err := s.LogAction(tx, user.ID, logCompanyID, "login manual", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		attrs := map[string]interface{}{
			"role":        "",
			"role_id":     "",
			"employee_id": "",
			"company_id":  "",
		}
		if employee.ID != uuid.Nil {
			attrs["employee_id"] = employee.ID.String()
			attrs["role_id"] = employee.RoleID.String()
			attrs["company_id"] = employee.CompanyProfileID.String()
			if employee.Role.Name != "" {
				attrs["role"] = employee.Role.Name
			}
		} else if user.CompanyProfileID != nil {
			attrs["company_id"] = user.CompanyProfileID.String()
		}

		attrBytes, _ := json.Marshal(attrs)
		if err := tx.Model(&user).Update("attributes", attrBytes).Error; err != nil {
			return fmt.Errorf("failed to update attributes: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	var attrs map[string]interface{}
	_ = json.Unmarshal(user.Attributes, &attrs)

	role := ""
	roleID := ""
	companyID := ""
	if v, ok := attrs["role"].(string); ok {
		role = v
	}
	if v, ok := attrs["role_id"].(string); ok {
		roleID = v
	}
	if v, ok := attrs["company_id"].(string); ok {
		companyID = v
	}

	payload := dto.UserPayload{
		UserID:     user.ID.String(),
		Name:       name,
		Email:      user.Email,
		Role:       role,
		RoleID:     roleID,
		CompanyID:  companyID,
		IsVerified: user.IsVerified,
	}

	return &dto.LoginResponse{
		IsNew:        false,
		RequiresOTP:  true,
		NeedsProfile: user.NeedsProfile,
		Data:         payload,
	}, nil
}


func (s *AuthService) Logout(tokenStr, ipAddress string) error {
	claims, err := utils.ValidateJWT(tokenStr)
	if err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl <= 0 {
			return errors.New("token already expired")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := s.RedisClient.Set(ctx, "blacklist:"+tokenStr, "true", ttl).Err(); err != nil {
			return fmt.Errorf("failed to blacklist token: %w", err)
		}

		logCompanyID := uuid.Nil
		if user.CompanyProfileID != nil {
			logCompanyID = *user.CompanyProfileID
		}

		if err := s.LogAction(tx, user.ID, logCompanyID, "logout", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}
