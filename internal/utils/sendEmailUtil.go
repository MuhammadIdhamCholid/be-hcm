package utils

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"html/template"
	"humadify/config"
	"humadify/database"
	"humadify/internal/models"
	"net/smtp"
	"time"

	"github.com/redis/go-redis/v9"
)


const otpTTL = 10 * time.Minute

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

	// 🔹 Gunakan header email dengan format HTML
	msg := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n"+
		"%s", user, to, subject, body)

	if err := smtp.SendMail(addr, auth, user, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}

	return nil
}


func GenerateEmployeeEmail(fullName, email string, password string) string {
	n := ""
	e := ""

	if fullName != "" {
		n = fullName
	}

	if email != "" {
		e = email
	}
	
	return fmt.Sprintf(
		"Hello %s,\n\nAkun Anda telah dibuat.\nEmail: %s\nPassword: %s\n\nSilakan login dan ubah password Anda segera.\n\nTerima kasih.",
		n, e, password,
	)
}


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

	tmpl, err := template.ParseFiles("internal/template/otp.html")
	if err != nil {
		return "", fmt.Errorf("failed load otp template: %w", err)
	}

	data := struct {
		OTP  string
		TTL  int
		Year int
	}{
		OTP:  otp,
		TTL:  int(otpTTL.Minutes()),
		Year: time.Now().Year(),
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return "", fmt.Errorf("failed execute otp template: %w", err)
	}

	subject := "Kode OTP Verifikasi Anda"

	if err := SendEmail(email, subject, body.String()); err != nil {
		_ = database.RedisClient.Del(ctx, key).Err()
		return "", fmt.Errorf("failed to send otp email: %w", err)
	}

	return otp, nil
}

// func SendOTPToEmail(email string) (string, error) {
// 	ctx := context.Background()
// 	otp, err := GenerateOTP(6)
// 	if err != nil {
// 		return "", fmt.Errorf("failed generate otp: %w", err)
// 	}

// 	key := fmt.Sprintf("otp:%s", email)
// 	if err := database.RedisClient.Set(ctx, key, otp, otpTTL).Err(); err != nil {
// 		return "", fmt.Errorf("failed store otp: %w", err)
// 	}

// 	sub := "Kode OTP Verifikasi"
// 	body := fmt.Sprintf(
// 		"Kode OTP Anda: %s\nKode berlaku selama %d menit.", 
// 		otp, int(otpTTL.Minutes()),
// 	)

// 	if err := SendEmail(email, sub, body); err != nil {
// 		_ = database.RedisClient.Del(ctx, key).Err()
// 		return "", fmt.Errorf("failed to send otp email: %w", err)
// 	}

// 	return otp, nil
// }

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

func SendUpdatePasswordEmployeeOTP(email string) (string, error) {
	ctx := context.Background()
	otp, err := GenerateOTP(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate otp: %w", err)
	}

	key := fmt.Sprintf("otp:update-password:%s", email)
	if err := database.RedisClient.Set(ctx, key, otp, otpTTL).Err(); err != nil {
		return "", fmt.Errorf("failed to store otp: %w", err)
	}

	subject := "OTP Update Password"
	body := fmt.Sprintf("Kode OTP untuk mengubah password Anda: %s\nKode berlaku selama %d menit.", otp, int(otpTTL.Minutes()))

	if err := SendEmail(email, subject, body); err != nil {
		_ = database.RedisClient.Del(ctx, key).Err()
		return "", fmt.Errorf("failed to send otp email: %w", err)
	}

	return otp, nil
}

func ResendUpdatePasswordEmployeeOTP(email string) (string, error) {
	ctx := context.Background()
	key := fmt.Sprintf("otp:update-password:%s", email)

	_ = database.RedisClient.Del(ctx, key).Err()

	otp, err := GenerateOTP(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate otp: %w", err)
	}

	if err := database.RedisClient.Set(ctx, key, otp, otpTTL).Err(); err != nil {
		return "", fmt.Errorf("failed to store otp: %w", err)
	}

	subject := "Resend OTP Update Password"
	body := fmt.Sprintf("Kode OTP baru untuk mengubah password Anda: %s\nKode berlaku selama %d menit.", otp, int(otpTTL.Minutes()))

	if err := SendEmail(email, subject, body); err != nil {
		_ = database.RedisClient.Del(ctx, key).Err()
		return "", fmt.Errorf("failed to send otp email: %w", err)
	}

	return otp, nil
}

func VerifyUpdatePasswordOTP(email, otp string) error {
	ctx := context.Background()
	key := fmt.Sprintf("otp:update-password:%s", email)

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

func SendCompanyNotificationEmail(to string, company *models.CompanyProfile, availablePackages []models.Package) error {
	if to == "" {
		return fmt.Errorf("recipient email is empty")
	}

	var activeHistory *models.CompanyPackageHistory
	for i := range company.CompanyPackageHistory {
		if company.CompanyPackageHistory[i].IsActive {
			activeHistory = &company.CompanyPackageHistory[i]
			break
		}
	}

	trialEnd := "N/A"
	if activeHistory != nil && activeHistory.EndDate != nil {
		trialEnd = activeHistory.EndDate.Format("02 January 2006")
	}

	activePackageName := "Tidak ada"
	if company.CurrentPackage != nil {
		activePackageName = company.CurrentPackage.Name
	}

	data := struct {
		CompanyName       string
		ActivePackage     string
		TrialEnd          string
		AvailablePackages []models.Package
		Year              int
	}{
		CompanyName:       company.Name,
		ActivePackage:     activePackageName,
		TrialEnd:          trialEnd,
		AvailablePackages: availablePackages,
		Year:              time.Now().Year(),
	}

	tmpl, err := template.ParseFiles("internal/template/companyNotification.html")
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	subject := fmt.Sprintf("Perusahaan '%s' Berhasil Dibuat", company.Name)

	if err := SendEmail(to, subject, body.String()); err != nil {
		return fmt.Errorf("failed to send company notification email: %w", err)
	}

	return nil
}
