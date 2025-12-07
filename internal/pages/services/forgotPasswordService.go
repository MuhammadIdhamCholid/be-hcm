package services

import (
	"fmt"
	"humadify/internal/dto"
	"humadify/internal/models"
	"humadify/internal/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ForgotPasswordServiceInterface interface {
	LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error
	RequestForgotPassword(req dto.ForgotPasswordRequest, ipAddress string) (*dto.ForgotPasswordResponse, error)
	VerifyOTPPassword(req dto.VerifyOTPRequest, userID uuid.UUID, ipAddress string) (*dto.VerifyOTPPasswordResponse, error)
	ResendOTPPassword(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error)
	ResetPassword(token string, req dto.ResetPasswordRequest, ipAddress string) (*dto.ResetPasswordResponse, error)
}

type ForgotPasswordService struct {
	DB *gorm.DB
}

func NewForgotPasswordService(db *gorm.DB) *ForgotPasswordService {
	return &ForgotPasswordService{DB: db}
}

func (s *ForgotPasswordService) LogAction(tx *gorm.DB, userID, companyID uuid.UUID, action, ipAddress string) error {
	var employee models.Employee
	var employeeName string

	if err := tx.First(&employee, "user_id = ?", userID).Error; err == nil {
		employeeName = employee.FullName
	} else {
		employeeName = "New User"
	}

	logEntry := models.LogAction{
		ID:               uuid.New(),
		UserID:           &userID,
		CompanyProfileID: &companyID,
		Action:           fmt.Sprintf("%s by %s", action, employeeName),
		IPAddress:        ipAddress,
		DateTime:         time.Now(),
	}

	if err := tx.Create(&logEntry).Error; err != nil {
		return fmt.Errorf("failed to create log entry: %w", err)
	}

	return nil
}

func (s *ForgotPasswordService) RequestForgotPassword(req dto.ForgotPasswordRequest, ipAddress string) (*dto.ForgotPasswordResponse, error) {
	var resp *dto.ForgotPasswordResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Where("email = ?", req.Email).First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		if _, err := utils.SendResetPasswordOTP(req.Email); err != nil {
			return fmt.Errorf("failed to send OTP: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, user.ID, companyID, "forgot password otp sent", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.ForgotPasswordResponse{
			UserID:  user.ID,
			Message: "OTP has been sent to your email",
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *ForgotPasswordService) VerifyOTPPassword(req dto.VerifyOTPRequest, userID uuid.UUID, ipAddress string) (*dto.VerifyOTPPasswordResponse, error) {
	var resp *dto.VerifyOTPPasswordResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		if err := utils.VerifyResetPasswordOTP(user.Email, req.OTP); err != nil {
			return err
		}

		resetToken, err := utils.GenerateResetPasswordToken(user.ID.String(), user.Email)
		if err != nil {
			return fmt.Errorf("failed to generate reset token: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, user.ID, companyID, "verified otp reset password", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.VerifyOTPPasswordResponse{
			Message:    "OTP verified successfully",
			ResetToken: resetToken,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *ForgotPasswordService) ResendOTPPassword(userID uuid.UUID, ipAddress string) (*dto.ResendOTPResponse, error) {
	var resp *dto.ResendOTPResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Where("id = ?", userID).First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		if _, err := utils.SendResetPasswordOTP(user.Email); err != nil {
			return fmt.Errorf("failed to send otp: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, user.ID, companyID, "forgot password otp resend", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.ResendOTPResponse{
			Message: "OTP resent successfully",
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *ForgotPasswordService) ResetPassword(token string, req dto.ResetPasswordRequest, ipAddress string) (*dto.ResetPasswordResponse, error) {
	var resp *dto.ResetPasswordResponse

	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if req.NewPassword != req.ConfirmPassword {
			return fmt.Errorf("passwords do not match")
		}

		claims, err := utils.ValidateResetPasswordToken(token)
		if err != nil {
			return fmt.Errorf("invalid or expired reset token: %w", err)
		}

		var user models.User
		if err := tx.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		if err := tx.Model(&user).Updates(map[string]interface{}{
			"password":   req.NewPassword,
			"updated_at": time.Now(),
		}).Error; err != nil {
			return fmt.Errorf("failed to reset password: %w", err)
		}

		companyID := uuid.Nil
		if user.CompanyProfileID != nil {
			companyID = *user.CompanyProfileID
		}

		var employee models.Employee
		if err := tx.Where("user_id = ? AND company_profile_id = ?", user.ID, companyID).First(&employee).Error; err != nil {
			return fmt.Errorf("cannot log action: employee not found")
		}

		if err := s.LogAction(tx, user.ID, companyID, "reset password", ipAddress); err != nil {
			return fmt.Errorf("failed to log action: %w", err)
		}

		resp = &dto.ResetPasswordResponse{
			Message: "Password has been reset successfully",
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}
