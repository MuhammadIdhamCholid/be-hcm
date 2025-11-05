package services

import (
	"fmt"
	"hcmosi-backend/internal/dto"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ForgotPasswordServiceInterface interface {
	LogAction(userID, companyID uuid.UUID, action string) error
	RequestForgotPassword(req dto.ForgotPasswordRequest) (*dto.ForgotPasswordResponse, error)
	VerifyOTP(req dto.VerifyOTPForgotPasswordRequest) (*dto.VerifyOTPPasswordResponse, error)
	ResendOTP(userID uuid.UUID) (*dto.SendOTPResponse, error)
	ResetPassword(token string, req dto.ResetPasswordRequest) (*dto.ResetPasswordResponse, error)
}

type ForgotPasswordService struct {
	DB *gorm.DB
}

func NewForgotPasswordService(db *gorm.DB) *ForgotPasswordService {
	return &ForgotPasswordService{DB: db}
}

func (s *ForgotPasswordService) LogAction(userID, companyID uuid.UUID, action string) error {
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

func (s *ForgotPasswordService) RequestForgotPassword(req dto.ForgotPasswordRequest) (*dto.ForgotPasswordResponse, error) {
	var user models.Users
	if err := s.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if _, err := utils.SendResetPasswordOTP(req.Email); err != nil {
		return nil, fmt.Errorf("failed to send OTP: %w", err)
	}

	companyID := uuid.Nil
	if user.CompanyID != nil {
		companyID = *user.CompanyID
	}
	_ = s.LogAction(user.ID, companyID, "forgot-password-otp-sent")

	return &dto.ForgotPasswordResponse{
		Message: "OTP has been sent to your email",
	}, nil
}

func (s *ForgotPasswordService) VerifyOTP(req dto.VerifyOTPForgotPasswordRequest) (*dto.VerifyOTPPasswordResponse, error) {
	// cari user berdasarkan userId
	var user models.Users
	if err := s.DB.First(&user, "id = ?", req.UserID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// verifikasi OTP
	if err := utils.VerifyResetPasswordOTP(user.Email, req.OTP); err != nil {
		return nil, err
	}

	// generate reset password token (JWT)
	resetToken, err := utils.GenerateResetPasswordToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate reset token: %w", err)
	}

	// log action
	companyID := uuid.Nil
	if user.CompanyID != nil {
		companyID = *user.CompanyID
	}
	_ = s.LogAction(user.ID, companyID, "verify-otp-success")

	return &dto.VerifyOTPPasswordResponse{
		Message:    "OTP verified successfully",
		ResetToken: resetToken,
	}, nil
}


func (s *ForgotPasswordService) ResendOTP(userID uuid.UUID) (*dto.SendOTPResponse, error) {
	var user models.Users
	if err := s.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if _, err := utils.SendResetPasswordOTP(user.Email); err != nil {
		return nil, fmt.Errorf("failed to send otp: %w", err)
	}

	return &dto.SendOTPResponse{
		Message: "OTP resent successfully",
	}, nil
}


func (s *ForgotPasswordService) ResetPassword(token string, req dto.ResetPasswordRequest) (*dto.ResetPasswordResponse, error) {
	// validasi confirm password
	if req.NewPassword != req.ConfirmPassword {
		return nil, fmt.Errorf("passwords do not match")
	}

	// validasi reset token
	claims, err := utils.ValidateResetPasswordToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired reset token: %w", err)
	}

	// ambil user dari claims
	var user models.Users
	if err := s.DB.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// update password
	if err := s.DB.Model(&user).Updates(map[string]interface{}{
		"password":   req.NewPassword, // sebaiknya di-hash sebelum save!
		"updated_at": time.Now(),
	}).Error; err != nil {
		return nil, fmt.Errorf("failed to reset password: %w", err)
	}

	companyID := uuid.Nil
	if user.CompanyID != nil {
		companyID = *user.CompanyID
	}
	_ = s.LogAction(user.ID, companyID, "reset-password")

	return &dto.ResetPasswordResponse{
		Message: "Password has been reset successfully",
	}, nil
}

