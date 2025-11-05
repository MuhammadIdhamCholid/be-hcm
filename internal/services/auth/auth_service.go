package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hcmosi-backend/database"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/utils"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AuthServiceInterface interface {
	LogAction(userID, companyID uuid.UUID, action string) error
	VerifyFirebaseIDToken(idToken string) (*auth.Token, error)
	FindOrCreateUser(firebaseToken *auth.Token) (*models.Users, bool, error)
	HandleOAuthLogin(firebaseToken *auth.Token, enforcer *casbin.Enforcer) (*dto.OAuthLoginResponse, error)
	VerifyOTP(userID uuid.UUID, otp string) (*dto.VerifyOTPResponse, error)
	ResendOTP(userID uuid.UUID) (*dto.SendOTPResponse, error)
	LoginManual(req dto.LoginRequest) (*dto.LoginResponse, error)
	Logout(tokenStr string) error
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

func (s *AuthService) LogAction(userID, companyID uuid.UUID, action string) error {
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

func (s *AuthService) FindOrCreateUser(firebaseToken *auth.Token) (*models.Users, bool, error) {
	email, ok := firebaseToken.Claims["email"].(string)
	if !ok || email == "" {
		return nil, false, errors.New("firebase token missing email")
	}

	var user models.Users
	err := s.DB.Where("email = ?", email).First(&user).Error
	uid := firebaseToken.UID
	if uid == "" {
		return nil, false, errors.New("firebase token missing uid")
	}

	isNew := false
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

		user.CompanyID = nil
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		if err := s.DB.Create(&user).Error; err != nil {
			return nil, false, fmt.Errorf("failed to create user: %w", err)
		}

		isNew = true
	} else if err != nil {
		return nil, false, fmt.Errorf("database error: %w", err)
	}

	if user.FirebaseUID == nil || *user.FirebaseUID != uid {
		user.FirebaseUID = &uid
		_ = s.DB.Model(&user).Update("firebase_uid", uid).Error
	}

	return &user, isNew, nil
}

func (s *AuthService) HandleOAuthLogin(firebaseToken *auth.Token, enforcer *casbin.Enforcer) (*dto.OAuthLoginResponse, error) {
	user, isNew, err := s.FindOrCreateUser(firebaseToken)
	if err != nil {
		return nil, err
	}

	_, err = utils.SendOTPToEmail(user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to send otp: %w", err)
	}

	var attrs map[string]interface{}
	if err := json.Unmarshal(user.Attributes, &attrs); err != nil {
		attrs = map[string]interface{}{}
	}

	role := "guest"
	if v, ok := attrs["role"].(string); ok && v != "" {
		role = v
	}

	var roleID string
	if v, ok := attrs["role_id"].(string); ok {
		roleID = v
	}

	var companyID string
	if user.CompanyID != nil {
		companyID = user.CompanyID.String()
	}

	// logging
	action := "login oauth"
	if isNew {
		action = "register"
	}

	companyUUID := uuid.Nil
	if user.CompanyID != nil {
		companyUUID = *user.CompanyID
	}

	if err := s.LogAction(user.ID, companyUUID, action); err != nil {
		return nil, fmt.Errorf("failed to log action: %w", err)
	}

	var name string
	if !isNew {
		var employee models.Employee
		if err := s.DB.Where("user_id = ?", user.ID).First(&employee).Error; err == nil {
			name = employee.Name
		}
	}

	return &dto.OAuthLoginResponse{
		IsNew:        isNew,
		RequiresOTP:  true,
		NeedsProfile: user.NeedsProfile,
		Data: dto.UserPayload{
			UserID:     user.ID,
			Name:       name,
			Email:      user.Email,
			Role:       role,
			RoleID:     roleID,
			CompanyID:  companyID,
			IsVerified: user.IsVerified,
		},
	}, nil
}

func (s *AuthService) VerifyOTP(userID uuid.UUID, otp string) (*dto.VerifyOTPResponse, error) {
	ctx := context.Background()

	// find user by userID
	var user models.Users
	if err := s.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	key := fmt.Sprintf("otp:%s", user.Email)
	stored, err := s.RedisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, errors.New("otp not found or expired")
	} else if err != nil {
		return nil, fmt.Errorf("redis error: %w", err)
	}

	if stored != otp {
		return nil, errors.New("invalid otp")
	}

	// mark verified
	if err := s.DB.Model(&user).Updates(map[string]interface{}{
		"is_verified": true,
		"updated_at":  time.Now(),
	}).Error; err != nil {
		return nil, fmt.Errorf("failed update user verified: %w", err)
	}

	// remove otp key
	_ = s.RedisClient.Del(ctx, key).Err()

	// parse role & attrs
	var attrs map[string]interface{}
	if err := json.Unmarshal(user.Attributes, &attrs); err != nil {
		attrs = map[string]interface{}{}
	}

	role := "guest"
	roleID := ""
	companyID := uuid.Nil.String()
	if v, ok := attrs["role"].(string); ok && v != "" {
		role = v
	}
	if v, ok := attrs["role_id"].(string); ok && v != "" {
		roleID = v
	}
	if user.CompanyID != nil {
		companyID = user.CompanyID.String()
	}

	// generate JWT
	token, err := utils.GenerateJWT(user.ID.String(), role, companyID, roleID, attrs)
	if err != nil {
		return nil, fmt.Errorf("failed generate jwt: %w", err)
	}

	// log login
	logCompanyID := uuid.Nil
	if user.CompanyID != nil {
		logCompanyID = *user.CompanyID
	}
	_ = s.LogAction(user.ID, logCompanyID, "login otp")

	return &dto.VerifyOTPResponse{
		AccessToken:  token,
		UserID:       user.ID.String(),
		Email:        user.Email,
		Role:         role,
		NeedsProfile: user.NeedsProfile,
	}, nil
}

func (s *AuthService) ResendOTP(userID uuid.UUID) (*dto.SendOTPResponse, error) {
	var user models.Users
	if err := s.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if _, err := utils.SendOTPToEmail(user.Email); err != nil {
		return nil, fmt.Errorf("failed to send otp: %w", err)
	}

	return &dto.SendOTPResponse{
		Message: "OTP resent successfully",
	}, nil
}

func (s *AuthService) LoginManual(req dto.LoginRequest) (*dto.LoginResponse, error) {
	var user models.Users
	if err := s.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	isValid := (user.Password != "" && req.Password == user.Password) ||
		(user.PasswordDefault != "" && req.Password == user.PasswordDefault)

	if !isValid {
		return nil, fmt.Errorf("invalid email or password")
	}

	// ambil atribut user
	var attrs map[string]interface{}
	if err := json.Unmarshal(user.Attributes, &attrs); err != nil {
		attrs = map[string]interface{}{}
	}

	role := ""
	roleID := ""
	companyID := ""
	if v, ok := attrs["role"].(string); ok {
		role = v
	}
	if v, ok := attrs["role_id"].(string); ok {
		roleID = v
	}
	if user.CompanyID != nil {
		companyID = user.CompanyID.String()
	}

	if !user.IsVerified {
		user.IsVerified = false
		_ = s.DB.Model(&user).Update("is_verified", false).Error
	}

	// === Kirim OTP ke email ===
	if _, err := utils.SendOTPToEmail(user.Email); err != nil {
		return nil, fmt.Errorf("failed to send otp: %w", err)
	}

	// log activity
	logCompanyID := uuid.Nil
	if user.CompanyID != nil {
		logCompanyID = *user.CompanyID
	}
	if err := s.LogAction(user.ID, logCompanyID, "login manual"); err != nil {
		return nil, fmt.Errorf("failed to log action: %w", err)
	}

	var name string
	var employee models.Employee
	if err := s.DB.Where("user_id = ?", user.ID).First(&employee).Error; err == nil {
		name = employee.Name
	}

	// response tanpa JWT, tapi dengan flag requiresOTP
	return &dto.LoginResponse{
		IsNew:        false,
		RequiresOTP:  true,              // OTP sudah dikirim
		NeedsProfile: user.NeedsProfile, // masih butuh profile completion atau tidak
		Data: dto.UserPayload{
			UserID:     user.ID,
			Name:       name,
			Email:      user.Email,
			Role:       role,
			RoleID:     roleID,
			CompanyID:  companyID,
			IsVerified: user.IsVerified,
		},
	}, nil
}

func (s *AuthService) Logout(tokenStr string) error {
	claims, err := utils.ValidateJWT(tokenStr)
	if err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %w", err)
	}

	// cari user dari DB
	var user models.Users
	if err := s.DB.First(&user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// hitung TTL token
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return errors.New("token already expired")
	}

	// blacklist token di Redis
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := database.RedisClient.Set(ctx, "blacklist:"+tokenStr, "true", ttl).Err(); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	// log activity
	logCompanyID := uuid.Nil
	if user.CompanyID != nil {
		logCompanyID = *user.CompanyID
	}
	if err := s.LogAction(user.ID, logCompanyID, "logout"); err != nil {
		return fmt.Errorf("failed to log action: %w", err)
	}

	return nil
}
