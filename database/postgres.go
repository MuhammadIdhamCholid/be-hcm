package database

import (
	"fmt"
	"hcmosi-backend/config"
	"hcmosi-backend/internal/models"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectPostgres() {
	cfg := config.Cfg
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort, cfg.DBSSL, cfg.Timezone)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Minute * 5)

	DB = db
	fmt.Println("✅ Postgres initialized successfully")

	if err := DB.AutoMigrate(
		&models.Users{},
		&models.Company{},
		&models.CompanyShift{},
		&models.Role{},
		&models.Permissions{},
		&models.RolePermission{},
		&models.Employee{},
		&models.Notification{},
		&models.LeaveTicket{},
		&models.LeaveRequest{},
		&models.Attendance{},
		&models.Logs{},
		&models.CasbinRule{},
	); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

}
