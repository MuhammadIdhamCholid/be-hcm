package database

import (
	"bufio"
	"fmt"
	"humadify/config"
	"humadify/internal/models"
	"log"
	"os"
	"strings"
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

	// log.Println("🧹 Cleaning up orphaned data in role_permissions before migration...")
	// db.Exec(`
	// 	DELETE FROM role_permissions
	// 	WHERE role_id NOT IN (SELECT id FROM roles)
	// 	   OR permission_id NOT IN (SELECT id FROM permissions);
	// `)

	// log.Println("🧹 Cleaning up orphaned data in work_plan_departments before migration...")
	// db.Exec(`
	// 	DELETE FROM work_plan_departments
	// 	WHERE work_plan_id NOT IN (SELECT id FROM work_plans);
	// `)

	// if db.Migrator().HasTable("role_permissions") {
	// 	log.Println("⚠️ Dropping existing role_permissions table (old structure)...")
	// 	if err := db.Migrator().DropTable("role_permissions"); err != nil {
	// 		log.Printf("[WARN] Failed to drop role_permissions: %v", err)
	// 	}
	// }

	if err := db.AutoMigrate(
		// ===== Core =====
		&models.User{},
		&models.CompanyProfile{},
		&models.File{},
		&models.Package{},
		&models.CompanyPackageHistory{},

		// ===== Auth / ACL =====
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.CasbinRule{},

		// ===== HR Master =====
		&models.Department{},
		&models.Shift{},
		&models.WorkDay{},
		&models.ShiftWorkDay{},
		&models.AttendanceRule{},
		&models.RollingShiftRule{},
		&models.RollingShiftPattern{},

		// ===== Employee =====
		&models.Employee{},
		&models.ShiftAssignment{},

		// ===== Work Plan (PARENT DULU!) =====
		&models.WorkPlan{},
		&models.WorkTask{},

		// ===== Relasi Work Plan (CHILD) =====
		&models.WorkPlanDepartment{},
		&models.WorkTaskAssignees{},

		// ===== Attendance & Leave =====
		&models.LeaveBalance{},
		&models.WorkLeave{},
		&models.Attendance{},

		// ==== Job Vacancies & Applicants =====
		&models.JobVacancy{},
		&models.Applicant{},

		// ===== Log =====
		&models.LogAction{},
	); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	fmt.Println("✅ Database migrated successfully")
}

func DropAllTables(db *gorm.DB) error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Apakah Anda yakin ingin menghapus semua tabel? (Y/N): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}

	input = strings.TrimSpace(input)

	if input != "Y" && input != "y" {
		fmt.Println("❌ Operasi dibatalkan. Semua tabel tetap aman.")
		return nil
	}

	tableNames := []string{
		"users",
		"company_profiles",
		"files",
		"packages",
		"company_package_histories",
		"roles",
		"permissions",
		"role_permissions",
		"casbin_rules",
		"departments",
		"shifts",
		"work_days",
		"shift_work_days",
		"attendance_rules",
		"rolling_shift_rules",
		"rolling_shift_patterns",
		"employees",
		"shift_assignments",
		"work_plans",
		"work_tasks",
		"work_plan_departments",
		"work_task_assignees",
		"leave_balances",
		"attendances",
		"work_leaves",
		"job_vacancies",
		"applicants",
		"log_actions",
	}

	fmt.Println("⚠️ Menghapus semua tabel...")

	for _, t := range tableNames {
		sql := fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE;", t)
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("failed to drop table %s: %w", t, err)
		}
	}

	fmt.Println("✅ Semua tabel berhasil dihapus")
	return nil
}
