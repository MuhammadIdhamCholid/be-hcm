package services

import (
	"context"
	"errors"
	"fmt"
	"humadify/database"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"strings"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthServiceInterface interface {
	VerifyFirebaseIDToken(idToken string) (*auth.Token, error)
	HandleOAuth(idToken, ipAddress string) (*dto.AuthResponse, error)
	VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.AuthResponse, error)
	ResendOTP(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error)
	LoginManual(req dto.LoginRequest, ipAddress string) (*dto.AuthResponse, error)
	Logout(tokenStr, ipAddress string) error
}

type AuthService struct {
	PermissionForUser  RolePermissionServiceInterface
	CompanyInfoForUser CompanyProfileServiceInterface
	FirebaseClient     *auth.Client
	RedisClient        *redis.Client
	DB                 *gorm.DB
}

func NewAuthService(permissionForUser RolePermissionServiceInterface, companyInfoForUser CompanyProfileServiceInterface, rc *redis.Client, fc *auth.Client, db *gorm.DB) AuthServiceInterface {
	return &AuthService{
		PermissionForUser:  permissionForUser,
		CompanyInfoForUser: companyInfoForUser,
		RedisClient:        rc,
		FirebaseClient:     fc,
		DB:                 db,
	}
}

const DefaultPassword = "passwordhcmosi"

func (s *AuthService) VerifyFirebaseIDToken(idToken string) (*auth.Token, error) {
	ctx := context.Background()
	token, err := s.FirebaseClient.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return token, nil
}

// func (s *AuthService) HandleOAuth(idToken, ipAddress string) (*dto.AuthResponse, error) {
// 	ctx := context.Background()

// 	fbToken, err := s.VerifyFirebaseIDToken(idToken)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid firebase token: %w", err)
// 	}

// 	email, ok := fbToken.Claims["email"].(string)
// 	if !ok || email == "" {
// 		return nil, errors.New("email tidak ditemukan di firebase token")
// 	}
// 	email = strings.ToLower(email)

// 	var user models.User
// 	result := s.DB.WithContext(ctx).
// 		Where("email = ?", email).
// 		Preload("Employees.Role").
// 		First(&user)

// 	if errors.Is(result.Error, gorm.ErrRecordNotFound) {

// 		err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
// 			user = models.User{
// 				Email:           email,
// 				Password:        DefaultPassword,
// 				PasswordDefault: DefaultPassword,
// 				IsVerified:      false, // ⬅ user baru belum verified
// 				NeedsProfile:    true,  // ⬅ user baru wajib lengkapi profile
// 			}

// 			if err := tx.Create(&user).Error; err != nil {
// 				return fmt.Errorf("failed create user: %w", err)
// 			}
// 			return nil
// 		})

// 		if err != nil {
// 			return nil, err
// 		}

// 	} else if result.Error != nil {
// 		return nil, fmt.Errorf("failed fetch user: %w", result.Error)
// 	}

// 	otp, err := utils.SendOTPToEmail(user.Email)
// 	fmt.Println("otp", otp, "userID", user.ID.String())
// 	if err != nil {
// 		return nil, fmt.Errorf("failed send otp: %w", err)
// 	}

// 	if err := utils.SaveOTPToRedis(database.RedisClient, user.ID, otp); err != nil {
// 		return nil, fmt.Errorf("failed save otp redis: %w", err)
// 	}

// 	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "OAuth Login Requested", ipAddress)

// 	var roleName, fullName string

// 	if len(user.Employees) > 0 {
// 		e := user.Employees[0]
// 		fullName = e.FullName
// 		if e.Role != nil {
// 			roleName = e.Role.Name
// 		}
// 	}

// 	perms, err := s.PermissionForUser.GetPermissionsForUser(ctx, &user)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed get permissions: %w", err)
// 	}

// 	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed fetch company info: %w", err)
// 	}

// 	return &dto.AuthResponse{
// 		AccessToken:  "",
// 		RefreshToken: "",
// 		OtpRequest:   true,
// 		NeedsProfile: user.NeedsProfile,
// 		UserInfo: dto.UserInfo{
// 			ID:         user.ID.String(),
// 			EmployeeID: user.Employees[0].ID.String(),
// 			Name:       fullName,
// 			Email:      user.Email,
// 			Role:       roleName,
// 			Permission: perms,
// 			Verified:   user.IsVerified,
// 		},
// 		CompanyInfo: companyInfo,
// 	}, nil
// }

func (s *AuthService) HandleOAuth(idToken, ipAddress string) (*dto.AuthResponse, error) {
	ctx := context.Background()

	fbToken, err := s.VerifyFirebaseIDToken(idToken)
	if err != nil {
		return nil, fmt.Errorf("invalid firebase token: %w", err)
	}

	email, ok := fbToken.Claims["email"].(string)
	if !ok || email == "" {
		return nil, errors.New("email tidak ditemukan di firebase token")
	}
	email = strings.ToLower(email)

	var user models.User
	result := s.DB.WithContext(ctx).
		Where("email = ?", email).
		Preload("Employees.Role").
		Find(&user)

	// =======================
	// HANDLE USER NOT FOUND
	// =======================
	if errors.Is(result.Error, gorm.ErrRecordNotFound) || user.ID == uuid.Nil {
		err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			user = models.User{
				Email:           email,
				Password:        DefaultPassword,
				PasswordDefault: DefaultPassword,
				IsVerified:      false,
				NeedsProfile:    true,
			}

			if err := tx.Create(&user).Error; err != nil {
				return fmt.Errorf("failed create user: %w", err)
			}
			return nil
		})

		if err != nil {
			return nil, err
		}
	} else if result.Error != nil {
		return nil, fmt.Errorf("failed fetch user: %w", result.Error)
	}

	// =====================
	// SEND OTP
	// =====================
	otp, err := utils.SendOTPToEmail(user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed send otp: %w", err)
	}

	if err := utils.SaveOTPToRedis(database.RedisClient, user.ID, otp); err != nil {
		return nil, fmt.Errorf("failed save otp redis: %w", err)
	}

	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "OAuth Login Requested", ipAddress)

	// =========================
	// EXTRACT EMPLOYEE INFO
	// =========================
	var (
		employeeID string
		roleName   string
		fullName   string
	)

	if len(user.Employees) > 0 {
		e := user.Employees[0]
		employeeID = e.ID.String()
		fullName = e.FullName

		if e.Role != nil {
			roleName = e.Role.Name
		}
	} else {
		// Tidak ada employee -> kosong saja
		employeeID = ""
		fullName = ""
		roleName = ""
	}

	// =========================
	// PERMISSIONS & COMPANY
	// =========================
	perms, err := s.PermissionForUser.GetPermissionsForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed get permissions: %w", err)
	}

	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed fetch company info: %w", err)
	}

	// =========================
	// FINAL RESPONSE
	// =========================
	return &dto.AuthResponse{
		AccessToken:  "",
		RefreshToken: "",
		OtpRequest:   true,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			ID:         user.ID.String(),
			EmployeeID: employeeID, // ⬅ aman
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}


// func (s *AuthService) LoginManual(req dto.LoginRequest, ipAddress string) (*dto.AuthResponse, error) {
// 	ctx := context.Background()

// 	var user models.User

// 	err := s.DB.WithContext(ctx).
// 		Where("email = ?", strings.ToLower(req.Email)).
// 		Preload("Employees.Role").
// 		First(&user).Error

// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		return nil, errors.New("email atau password salah")
// 	}

// 	if err != nil {
// 		return nil, fmt.Errorf("failed fetch user: %w", err)
// 	}

// 	isMatch := req.Password == user.Password || req.Password == user.PasswordDefault
// 	if !isMatch {
// 		return nil, errors.New("email atau password tidak sesuai")
// 	}

// 	otp, err := utils.SendOTPToEmail(user.Email)
// 	fmt.Println("otp", otp, "userID", user.ID.String())
// 	if err != nil {
// 		return nil, fmt.Errorf("failed send otp: %w", err)
// 	}

// 	if err := utils.SaveOTPToRedis(database.RedisClient, user.ID, otp); err != nil {
// 		return nil, fmt.Errorf("failed save otp redis: %w", err)
// 	}

// 	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "Manual Login Requested", ipAddress)

// 	var fullName, roleName string
// 	var perms []dto.PermissionInfo

// 	if len(user.Employees) > 0 {
// 		emp := user.Employees[0]
// 		fullName = emp.FullName

// 		if emp.Role != nil {
// 			roleName = emp.Role.Name

// 			// permissions hanya untuk user yang punya role
// 			perms, err = s.PermissionForUser.GetPermissionsForUser(ctx, &user)
// 			if err != nil {
// 				return nil, fmt.Errorf("failed get permissions: %w", err)
// 			}
// 		}
// 	}

// 	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed fetch company info: %w", err)
// 	}

// 	return &dto.AuthResponse{
// 		AccessToken:  "",
// 		RefreshToken: "",
// 		OtpRequest:   true,
// 		NeedsProfile: user.NeedsProfile,
// 		UserInfo: dto.UserInfo{
// 			ID:         user.ID.String(),
// 			EmployeeID: user.Employees[0].ID.String(),
// 			Name:       fullName,
// 			Email:      user.Email,
// 			Role:       roleName,
// 			Permission: perms,
// 			Verified:   user.IsVerified,
// 		},
// 		CompanyInfo: companyInfo,
// 	}, nil
// }

func (s *AuthService) LoginManual(req dto.LoginRequest, ipAddress string) (*dto.AuthResponse, error) {
	ctx := context.Background()

	var user models.User

	err := s.DB.WithContext(ctx).
		Where("email = ?", strings.ToLower(req.Email)).
		Preload("Employees.Role").
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("email atau password salah")
	}

	if err != nil {
		return nil, fmt.Errorf("failed fetch user: %w", err)
	}

	// ======================
	// PASSWORD CHECK
	// ======================
	isMatch := req.Password == user.Password || req.Password == user.PasswordDefault
	if !isMatch {
		return nil, errors.New("email atau password tidak sesuai")
	}

	// ======================
	// SEND OTP
	// ======================
	otp, err := utils.SendOTPToEmail(user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed send otp: %w", err)
	}

	if err := utils.SaveOTPToRedis(database.RedisClient, user.ID, otp); err != nil {
		return nil, fmt.Errorf("failed save otp redis: %w", err)
	}

	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "Manual Login Requested", ipAddress)

	// ======================
	// EMPLOYEE & ROLE INFO
	// ======================
	var fullName, roleName, employeeID string
	var perms []dto.PermissionInfo

	if len(user.Employees) > 0 {
		emp := user.Employees[0]
		employeeID = emp.ID.String()
		fullName = emp.FullName

		if emp.Role != nil {
			roleName = emp.Role.Name

			// load permissions hanya jika role ada
			perms, err = s.PermissionForUser.GetPermissionsForUser(ctx, &user)
			if err != nil {
				return nil, fmt.Errorf("failed get permissions: %w", err)
			}
		}
	} else {
		// Tidak punya employee
		employeeID = ""
		fullName = ""
		roleName = ""
		perms = []dto.PermissionInfo{}
	}

	// ======================
	// COMPANY INFO
	// ======================
	companyInfo, err := s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
	if err != nil {
		return nil, fmt.Errorf("failed fetch company info: %w", err)
	}

	// ======================
	// RETURN RESPONSE
	// ======================
	return &dto.AuthResponse{
		AccessToken:  "",
		RefreshToken: "",
		OtpRequest:   true,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			ID:         user.ID.String(),
			EmployeeID: employeeID, // ⬅ AMAN
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}


// func (s *AuthService) VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.AuthResponse, error) {
// 	const maxAttempts = 5
// 	ctx := context.Background()

// 	otpData, err := utils.GetOTP(s.RedisClient, userID.String())
// 	if err != nil || otpData == nil {
// 		return nil, errors.New("otp expired or invalid")
// 	}

// 	if otpData.Attempts >= maxAttempts {
// 		return nil, errors.New("too many attempts, otp blocked")
// 	}

// 	if otpData.Code != otp {
// 		if err := utils.IncrementOTPAttempts(s.RedisClient, userID.String()); err != nil {
// 			return nil, fmt.Errorf("failed increment otp attempts: %w", err)
// 		}
// 		return nil, errors.New("invalid otp")
// 	}

// 	var user models.User
// 	err = s.DB.WithContext(ctx).
// 		Where("id = ?", userID).
// 		Preload("Employees.Role").
// 		First(&user).Error

// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		return nil, errors.New("user not found")
// 	}
// 	if err != nil {
// 		return nil, fmt.Errorf("failed fetch user: %w", err)
// 	}

// 	perms, err := s.PermissionForUser.GetPermissionsForUser(ctx, &user)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed get permissions: %w", err)
// 	}

// 	var companyInfo dto.CompanyInfo
// 	if user.CompanyProfileID != nil && *user.CompanyProfileID != uuid.Nil {
// 		companyInfo, err = s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
// 		if err != nil {
// 			return nil, fmt.Errorf("failed get company info: %w", err)
// 		}
// 	}

// 	var emp *models.Employee
// 	roleName := ""
// 	name := user.Email
// 	empID := uuid.Nil
// 	roleID := uuid.Nil

// 	if len(user.Employees) > 0 {
// 		emp = &user.Employees[0]
// 		name = emp.FullName
// 		empID = emp.ID

// 		if emp.Role != nil {
// 			roleName = emp.Role.Name
// 			roleID = emp.RoleID
// 		}
// 	}

// 	permissionNames := make([]string, len(perms))
// 	for i, p := range perms {
// 		permissionNames[i] = p.Name
// 	}

// 	accessToken, err := utils.GenerateJWT(
// 		user.ID.String(),
// 		roleName,
// 		func() string {
// 			if user.CompanyProfileID != nil {
// 				return user.CompanyProfileID.String()
// 			}
// 			return ""
// 		}(),
// 		roleID.String(),
// 		empID.String(),
// 		permissionNames,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}

// 	refreshToken, err := utils.GenerateRefreshToken(
// 		user.ID.String(),
// 		roleName,
// 		func() string {
// 			if user.CompanyProfileID != nil {
// 				return user.CompanyProfileID.String()
// 			}
// 			return ""
// 		}(),
// 		roleID.String(),
// 		empID.String(),
// 		permissionNames,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if !user.IsVerified {
// 		if err := s.DB.WithContext(ctx).
// 			Model(&user).
// 			Update("is_verified", true).Error; err != nil {
// 			return nil, fmt.Errorf("failed update user verified: %w", err)
// 		}
// 		user.IsVerified = true
// 	}

// 	_ = s.RedisClient.Del(ctx, "otp:"+user.ID.String())
// 	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "Login Success", ipAddress)

// 	return &dto.AuthResponse{
// 		AccessToken:  accessToken,
// 		RefreshToken: refreshToken,
// 		OtpRequest:   false,
// 		NeedsProfile: user.NeedsProfile,
// 		UserInfo: dto.UserInfo{
// 			ID:         user.ID.String(),
// 			EmployeeID: user.Employees[0].ID.String(),
// 			Name:       name,
// 			Email:      user.Email,
// 			Role:       roleName,
// 			Permission: perms,
// 			Verified:   user.IsVerified,
// 		},
// 		CompanyInfo: companyInfo,
// 	}, nil
// }

func (s *AuthService) VerifyOTP(userID uuid.UUID, otp, ipAddress string) (*dto.AuthResponse, error) {
	const maxAttempts = 5
	ctx := context.Background()

	// ======================
	// 1. VALIDATE OTP
	// ======================
	otpData, err := utils.GetOTP(s.RedisClient, userID.String())
	if err != nil || otpData == nil {
		return nil, errors.New("otp expired or invalid")
	}

	if otpData.Attempts >= maxAttempts {
		return nil, errors.New("too many attempts, otp blocked")
	}

	if otpData.Code != otp {
		if err := utils.IncrementOTPAttempts(s.RedisClient, userID.String()); err != nil {
			return nil, fmt.Errorf("failed increment otp attempts: %w", err)
		}
		return nil, errors.New("invalid otp")
	}

	// ======================
	// 2. FETCH USER
	// ======================
	var user models.User
	err = s.DB.WithContext(ctx).
		Where("id = ?", userID).
		Preload("Employees.Role").
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed fetch user: %w", err)
	}

	// ======================
	// 3. ROLE & PERMISSIONS
	// ======================
	var fullName, roleName, employeeID string
	var empID uuid.UUID
	var roleID uuid.UUID
	var perms []dto.PermissionInfo

	if len(user.Employees) > 0 {
		emp := user.Employees[0]
		fullName = emp.FullName
		employeeID = emp.ID.String()
		empID = emp.ID

		if emp.Role != nil {
			roleName = emp.Role.Name
			roleID = emp.RoleID

			perms, err = s.PermissionForUser.GetPermissionsForUser(ctx, &user)
			if err != nil {
				return nil, fmt.Errorf("failed get permissions: %w", err)
			}
		}
	} else {
		fullName = user.Email
		employeeID = ""
		roleName = ""
		perms = []dto.PermissionInfo{}
		roleID = uuid.Nil
		empID = uuid.Nil
	}

	// ======================
	// 4. COMPANY INFO
	// ======================
	var companyInfo dto.CompanyInfo
	if user.CompanyProfileID != nil && *user.CompanyProfileID != uuid.Nil {
		companyInfo, err = s.CompanyInfoForUser.GetCompanyForUser(ctx, &user)
		if err != nil {
			return nil, fmt.Errorf("failed get company info: %w", err)
		}
	}

	// ======================
	// 5. CREATE JWT TOKENS
	// ======================
	permissionNames := make([]string, len(perms))
	for i, p := range perms {
		permissionNames[i] = p.Name
	}

	companyIDStr := ""
	if user.CompanyProfileID != nil {
		companyIDStr = user.CompanyProfileID.String()
	}

	accessToken, err := utils.GenerateJWT(
		user.ID.String(),
		roleName,
		companyIDStr,
		roleID.String(),
		empID.String(),
		permissionNames,
	)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(
		user.ID.String(),
		roleName,
		companyIDStr,
		roleID.String(),
		empID.String(),
		permissionNames,
	)
	if err != nil {
		return nil, err
	}

	// ======================
	// 6. SET VERIFIED
	// ======================
	if !user.IsVerified {
		if err := s.DB.WithContext(ctx).
			Model(&user).
			Update("is_verified", true).Error; err != nil {
			return nil, fmt.Errorf("failed update user verified: %w", err)
		}
		user.IsVerified = true
	}

	// ======================
	// 7. CLEAR OTP & LOG
	// ======================
	_ = s.RedisClient.Del(ctx, "otp:"+user.ID.String())
	_ = utils.LogAction(s.DB, user.ID, uuid.Nil, "Login Success", ipAddress)

	// ======================
	// 8. FINAL RESPONSE
	// ======================
	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		OtpRequest:   false,
		NeedsProfile: user.NeedsProfile,
		UserInfo: dto.UserInfo{
			ID:         user.ID.String(),
			EmployeeID: employeeID, // ⬅ AMAN & KONSISTEN
			Name:       fullName,
			Email:      user.Email,
			Role:       roleName,
			Permission: perms,
			Verified:   user.IsVerified,
		},
		CompanyInfo: companyInfo,
	}, nil
}


func (s *AuthService) ResendOTP(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error) {
	ctx := context.Background()
	var user models.User

	err := s.DB.Transaction(func(tx *gorm.DB) error {

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).
			First(&user).Error; err != nil {
			return fmt.Errorf("user tidak ditemukan: %w", err)
		}

		limitKey := "otp:resend:" + userID.String()
		count, _ := s.RedisClient.Get(ctx, limitKey).Int()

		if count >= 3 {
			return errors.New("resend otp dibatasi, coba lagi nanti")
		}

		s.RedisClient.Incr(ctx, limitKey)
		s.RedisClient.Expire(ctx, limitKey, 1*time.Minute)

		otp, err := utils.SendOTPToEmail(user.Email)
		if err != nil {
			return fmt.Errorf("gagal mengirim otp: %w", err)
		}

		if err := utils.SaveOTPToRedis(s.RedisClient, user.ID, otp); err != nil {
			return fmt.Errorf("gagal set otp ke redis: %w", err)
		}

		_ = utils.LogAction(s.DB, userID, uuid.Nil, "Resend OTP", ipAddress)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &dto.ResendOTPResponse{
		Message: "berhasil mengirim ulang otp",
	}, nil
}

func (s *AuthService) Logout(tokenStr, ipAddress string) error {
	claims, err := utils.ValidateJWT(tokenStr)
	if err != nil {
		return fmt.Errorf("token tidak valid: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return fmt.Errorf("format user ID tidak valid: %w", err)
	}

	ctx := context.Background()
	isBlacklisted, _ := s.RedisClient.Get(ctx, "blacklist:"+tokenStr).Result()
	if isBlacklisted == "true" {
		return errors.New("token sudah tidak aktif")
	}

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user tidak ditemukan: %w", err)
		}

		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl <= 0 {
			return errors.New("token sudah kadaluarsa")
		}

		if err := s.RedisClient.Set(ctx, "blacklist:"+tokenStr, "true", ttl).Err(); err != nil {
			return fmt.Errorf("gagal memasukkan token ke blacklist: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		// Logging pakai tx
		_ = utils.LogAction(tx, userID, companyID, "Logout", ipAddress)

		return nil
	})

	return err
}
