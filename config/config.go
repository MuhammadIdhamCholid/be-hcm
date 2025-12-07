package config

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort        string
	AppEnv         string
	JwtSecret      string
	JWTSecretBytes []byte
	EncryptionKey  string
	EncryptionKeyB []byte
	Timezone       string

	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string
	DBSSL  string

	RedisAddr string
	RedisHost string
	RedisPort string
	RedisPass string

	MinioEndpoint  string
	MinioAccess    string
	MinioSecret    string
	MinioBucket    string
	MinioPublicURL string
	MinioUseSSL    bool

	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string

	ResetPasswordBaseURL string

	FirebasePath string

	DefaultUserPassword string
}

var Cfg Config

func LoadConfig(envFilePath ...string) {
	if len(envFilePath) > 0 && envFilePath[0] != "" {
		viper.SetConfigFile(envFilePath[0])
	} else {
		viper.SetConfigFile(".env")
	}

	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if env := viper.GetString("APP_ENV"); strings.ToLower(env) == "production" {
		viper.SetConfigFile(".env.prod")
	}

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: failed to read config file: %v", err)
	}

	Cfg = Config{
		AppEnv:        viper.GetString("APP_ENV"),
		AppPort:       viper.GetString("APP_PORT"),
		JwtSecret:     viper.GetString("JWT_SECRET"),
		EncryptionKey: viper.GetString("ENCRYPT_KEY"),
		Timezone:      viper.GetString("TIMEZONE"),

		DBHost: viper.GetString("DB_HOST"),
		DBPort: viper.GetString("DB_PORT"),
		DBUser: viper.GetString("DB_USER"),
		DBPass: viper.GetString("DB_PASSWORD"),
		DBName: viper.GetString("DB_NAME"),
		DBSSL:  viper.GetString("DB_SSLMODE"),

		RedisHost: viper.GetString("REDIS_HOST"),
		RedisPort: viper.GetString("REDIS_PORT"),
		RedisPass: viper.GetString("REDIS_PASSWORD"),
		RedisAddr: fmt.Sprintf("%s:%s", viper.GetString("REDIS_HOST"), viper.GetString("REDIS_PORT")),

		MinioEndpoint:  viper.GetString("MINIO_ENDPOINT"),
		MinioAccess:    viper.GetString("MINIO_ACCESS_KEY"),
		MinioSecret:    viper.GetString("MINIO_SECRET_KEY"),
		MinioBucket:    viper.GetString("MINIO_BUCKET_NAME"),
		MinioPublicURL: viper.GetString("MINIO_PUBLIC_URL"),
		MinioUseSSL:    viper.GetBool("MINIO_USE_SSL"),

		SMTPHost: viper.GetString("SMTP_HOST"),
		SMTPPort: viper.GetString("SMTP_PORT"),
		SMTPUser: viper.GetString("SMTP_USER"),
		SMTPPass: viper.GetString("SMTP_PASS"),

		ResetPasswordBaseURL: viper.GetString("RESET_PASSWORD_BASE_URL"),

		FirebasePath: viper.GetString("FIREBASE_PATH_FILE"),

		DefaultUserPassword: viper.GetString("DEFAULT_USER_PASSWORD"),
	}

	if Cfg.JwtSecret == "" {
		if secret := os.Getenv("JWT_SECRET"); secret != "" {
			Cfg.JwtSecret = secret
		} else {
			log.Fatalf("JWT secret not found")
		}
	}

	decodedJWT, err := base64.StdEncoding.DecodeString(Cfg.JwtSecret)
	if err != nil {
		log.Fatalf("failed to decode jwt secret: %v", err)
	}
	Cfg.JWTSecretBytes = decodedJWT

	if Cfg.EncryptionKey == "" {
		if key := os.Getenv("ENCRYPT_KEY"); key != "" {
			Cfg.EncryptionKey = key
		} else {
			log.Fatalf("encryption key not found")
		}
	}

	keyStr := strings.TrimSpace(Cfg.EncryptionKey)

	decodedKey, err := base64.StdEncoding.DecodeString(keyStr)
	if err == nil && isValidAESKeyLen(len(decodedKey)) {
		Cfg.EncryptionKeyB = decodedKey
	} else if isValidAESKeyLen(len(keyStr)) {
		Cfg.EncryptionKeyB = []byte(keyStr)
	} else {
		log.Fatalf("invalid encryption key length: %d (must be 16, 24, or 32 bytes)", len(keyStr))
	}

	log.Printf("✅ Config loaded (env: %s, port: %s)", Cfg.AppEnv, Cfg.AppPort)
}

func isValidAESKeyLen(n int) bool {
	return n == 16 || n == 24 || n == 32
}

func Atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
