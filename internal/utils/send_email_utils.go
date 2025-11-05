package utils

import (
	"context"
	"crypto/rand"
	"fmt"
	"hcmosi-backend/config"
	"hcmosi-backend/database"
	"net/smtp"
	"time"

	"github.com/redis/go-redis/v9"
)

func SendEmail(to, subject, body string) error {
	host := config.Cfg.SMTPHost
	port := config.Cfg.SMTPPort
	user := config.Cfg.SMTPUser
	pass := config.Cfg.SMTPPass

	if host == "" || port == "" || user == "" || pass == "" {
		return fmt.Errorf("SMTP configuration is missing")
	}

	addr := fmt.Sprintf("%s:%s", host, port)

	auth := smtp.PlainAuth("", user, pass, host)

	msg := fmt.Sprintf("From: %s\nTo: %s\nSubject: %s\n\n%s", user, to, subject, body)

	if err := smtp.SendMail(addr, auth, user, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}

	return nil
}


// ===== Employee =====

func GenerateEmployeeEmail(name, email, password string) string {
	return fmt.Sprintf(
		"Hello %s,\n\nAkun Anda telah dibuat.\nEmail: %s\nPassword: %s\n\nSilakan login dan ubah password Anda segera.\n\nTerima kasih.",
		name, email, password,
	)
}

// ===== Login OTP =====

const otpTTL = 10 * time.Minute

func GenerateOTP(length int) (string, error) {
	const digits = "0123456789"
	otp := make([]byte, 6)
	_, err := rand.Read(otp)
	if err != nil {
		return "", err
	}
	for i := 0; i < 6; i++ {
		otp[i] = digits[int(otp[i])%len(digits)]
	}
	return string(otp), nil
}

func SendOTPToEmail(email string) (string, error) {
	ctx := context.Background()
	otp, err := GenerateOTP(6)
	if err != nil {
		return "", fmt.Errorf("failed generate otp: %w", err)
	}

	key := fmt.Sprintf("otp:%s", email)
	if err := database.RedisClient.Set(ctx, key, otp, otpTTL).Err(); err != nil {
		return "", fmt.Errorf("failed store otp: %w", err)
	}

	sub := "Kode OTP Verifikasi"
	body := fmt.Sprintf(
		"Kode OTP Anda: %s\nKode berlaku selama %d menit.", 
		otp, int(otpTTL.Minutes()),
	)

	if err := SendEmail(email, sub, body); err != nil {
		_ = database.RedisClient.Del(ctx, key).Err()
		return "", fmt.Errorf("failed to send otp email: %w", err)
	}

	return otp, nil
}

// ===== Reset Password OTP =====
func SendResetPasswordOTP(email string) (string, error) {
	ctx := context.Background()
	otp, err := GenerateOTP(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate otp: %w", err)
	}

	key := fmt.Sprintf("otp:reset-password:%s", email)
	if err := database.RedisClient.Set(ctx, key, otp, otpTTL).Err(); err != nil {
		return "", fmt.Errorf("failed to store otp: %w", err)
	}

	sub := "Reset Password OTP"
	body := fmt.Sprintf(
		"Kode OTP untuk reset password Anda: %s\nKode berlaku selama %d menit.",
		otp, int(otpTTL.Minutes()),
	)

	if err := SendEmail(email, sub, body); err != nil {
		_ = database.RedisClient.Del(ctx, key).Err()
		return "", fmt.Errorf("failed to send otp email: %w", err)
	}

	return otp, nil
}

func VerifyResetPasswordOTP(email, otp string) error {
	ctx := context.Background()
	key := fmt.Sprintf("otp:reset-password:%s", email)
	stored, err := database.RedisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("otp not found or expired")
	} else if err != nil {
		return fmt.Errorf("redis error: %w", err)
	}

	if stored != otp {
		return fmt.Errorf("invalid otp")
	}

	_ = database.RedisClient.Del(ctx, key).Err()
	return nil
}
