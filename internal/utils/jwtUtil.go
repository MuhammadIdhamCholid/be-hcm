package utils

import (
	"errors"
	"humadify/config"
	"humadify/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

type CustomClaims struct {
	UserID           string   `json:"user_id"`
	EmployeeID       string   `json:"employee_id"`
	CompanyProfileID string   `json:"company_profile_id"`
	RoleID           string   `json:"role_id"`
	Role             string   `json:"role"`
	Permissions      []string `json:"permissions"`
	jwt.RegisteredClaims
}

func GenerateJWT(userID string, roleName string, companyProfileID string, roleID string, employeeID string, permissions []string) (string, error) {

	claims := CustomClaims{
		UserID:           userID,
		EmployeeID:       employeeID,
		CompanyProfileID: companyProfileID,
		RoleID:           roleID,
		Role:             roleName,
		Permissions:      permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    "hcmosi-backend",
			Audience:  []string{"hcmosi-frontend"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.Cfg.JWTSecretBytes)
}

func GenerateRefreshToken(userID string, roleName string, companyProfileID string, roleID string, employeeID string, permissions []string) (string, error) {
	claims := CustomClaims{
		UserID:           userID,
		EmployeeID:       employeeID,
		CompanyProfileID: companyProfileID,
		RoleID:           roleID,
		Role:             roleName,
		Permissions:      permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    "hcmosi-backend",
			Audience:  []string{"hcmosi-frontend"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.Cfg.JWTSecretBytes)
}

func GenerateTempJWT(user *models.User, employee *models.Employee) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"emp_id":  employee.ID.String(),
		"temp":    true,
		"exp":     time.Now().Add(30 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.Cfg.JWTSecretBytes)
}

func ValidateJWT(tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return config.Cfg.JWTSecretBytes, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

func GetJWTExpiration(tokenString string) (time.Time, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return time.Time{}, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if exp, ok := claims["exp"].(float64); ok {
			return time.Unix(int64(exp), 0), nil
		}
	}

	return time.Time{}, errors.New("exp claim not found")
}

// ==============================================

type ResetPasswordClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateResetPasswordToken(userID, email string) (string, error) {
	claims := ResetPasswordClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Issuer:    "hcmosi-backend",
			Audience:  []string{"hcmosi-frontend"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // token berlaku 15 menit
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   "reset-password",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.Cfg.JWTSecretBytes)
}

func ValidateResetPasswordToken(tokenStr string) (*ResetPasswordClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &ResetPasswordClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return config.Cfg.JWTSecretBytes, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*ResetPasswordClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	if claims.Subject != "reset-password" {
		return nil, errors.New("invalid reset token")
	}

	return claims, nil
}
