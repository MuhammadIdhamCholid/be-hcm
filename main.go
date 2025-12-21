// @title HCMOSI Backend API
// @version 1.0
// @description API untuk HCMOSI
// @termsOfService http://swagger.io/terms/

// @contact.name Gustian Prayoga Januar
// @contact.email gustianprayoga305@gmail.com

// @host https://humadify.oemahsolution.com
// @BasePath /
// @schemes https

// @securityDefinitions.apikey BearerToken
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token. Example: "Bearer {token}"

// @tag.name Authentication
// @tag.name Complete-Profile
// @tag.name Applicant-Management
// @tag.name Employee-Management
// @tag.name Attendance-Management
// @tag.name Department-Management
// @tag.name Job-Vacancy-Management
// @tag.name Shift-Management
// @tag.name Attendance-Rule
// @tag.name Work-Leave-Management
// @tag.name Employee-Profile
// @tag.name Company-Profile
// @tag.name Attendance
// @tag.name Role-And-Permission
// @tag.name Work-Leave
// @tag.name Work-Plan-And-Work-Task
// @tag.name Landing-Page

package main

import (
	"fmt"
	"humadify/config"
	"humadify/database"
	"humadify/internal/models"
	"humadify/internal/routes"
	"humadify/internal/utils"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

func main() {

	// Load .env
	config.LoadConfig()

	// Init Firebase
	database.InitFirebase()
	database.InitFirebaseAuth()

	// Connect Postgres
	database.ConnectPostgres()
	db := database.DB

	if err := database.DropAllTables(database.DB); err != nil {
		log.Fatalf("Error dropping tables: %v", err)
	}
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

	if err := utils.SeedPackages(db); err != nil {
		log.Fatalf("failed to seed packages: %v", err)
	} else {
		log.Println("✅ Packages seeded successfully")
	}

	// Connect Redis
	database.ConnectRedis()

	// Init MinIO
	database.InitMinio()

	// Init Casbin
	enforcer := config.InitCasbin(database.DB)

	// Setup Router
	r := routes.SetupRouter(database.DB, enforcer)

	// Start cron job untuk refresh leave ticket tiap tanggal 1 jam 00:00
	c := cron.New(cron.WithLocation(time.Local))
	_, err := c.AddFunc("0 0 1 * *", func() {
		log.Println("Running monthly leave ticket refresh...")
		if err := refreshTickets(db); err != nil {
			log.Printf("Error refreshing tickets: %v", err)
		} else {
			log.Println("Leave tickets refreshed successfully")
		}
	})
	if err != nil {
		log.Fatalf("failed to add cron func: %v", err)
	}
	c.Start()
	log.Println("Leave ticket scheduler started")

	addr := ":" + config.Cfg.AppPort
	port := config.Cfg.AppPort

	fmt.Println("🗄️ MinIO API available at:  http://localhost:9000")
	fmt.Println("📊 MinIO WebUI available at: http://localhost:9001")
	fmt.Printf("🚀 (Local) Server running at : http://localhost:%s\n", port)
	fmt.Printf("📚 (Local) Swagger docs available at: http://localhost:%s/swagger/index.html\n", port)

	// Run App (HTTP server)
	log.Printf("Server running in %s mode on %s", config.Cfg.AppEnv, addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func refreshTickets(db *gorm.DB) error {
	var tickets []models.LeaveBalance
	if err := db.Find(&tickets).Error; err != nil {
		return err
	}

	for _, t := range tickets {
		remaining := t.MaxQuantity - t.Used
		if remaining < t.MaxQuantity {
			t.Used = 0
			t.Year = time.Now().Year()
			t.UpdatedAt = time.Now()

			if err := db.Save(&t).Error; err != nil {
				fmt.Printf("Failed to update ticket for employee %s: %v\n", t.EmployeeID, err)
			} else {
				fmt.Printf("Ticket updated for employee %s : reset used to 0 for year %d\n", t.EmployeeID, t.Year)
			}
		} else {
			fmt.Printf("Ticket for employee %s is up-to-date (%d remaining)\n", t.EmployeeID, remaining)
		}
	}

	return nil
}
