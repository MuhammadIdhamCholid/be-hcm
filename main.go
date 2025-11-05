// @title HCMOSI Backend API
// @version 1.0
// @description API untuk autentikasi dan dashboard HCMOSI
// @termsOfService http://swagger.io/terms/

// @contact.name Gustian Prayoga Januar
// @contact.email gustianprayoga305@gmail.com

// @host 192.168.100.17:9090
// @BasePath /api
// @schemes http

package main

import (
	"fmt"
	"hcmosi-backend/config"
	"hcmosi-backend/database"
	"hcmosi-backend/internal/models"
	"hcmosi-backend/internal/routes"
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

	fmt.Println("🗄️ MinIO API available at:  http://192.168.100.17:9000")
	fmt.Println("📊 MinIO WebUI available at: http://192.168.100.17:9001")
	fmt.Printf("🚀 (Local) Server running at : http://localhost:%s\n", port)
	fmt.Printf("📚 (Local) Swagger docs available at: http://localhost:%s/swagger/index.html\n", port)

	// Run App (HTTP server)
	log.Printf("Server running in %s mode on %s", config.Cfg.AppEnv, addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func refreshTickets(db *gorm.DB) error {
	var tickets []models.LeaveTicket
	if err := db.Find(&tickets).Error; err != nil {
		return err
	}

	for _, t := range tickets {
		remaining := t.Quantity - t.Used
		if remaining < t.MaxQuantity {
			t.Quantity = t.MaxQuantity
			t.UpdatedAt = time.Now()
			if err := db.Save(&t).Error; err != nil {
				fmt.Printf("Failed to update ticket for employee %s type %s: %v\n", t.EmployeeID, t.LeaveType, err)
			} else {
				fmt.Printf("Ticket updated for employee %s type %s: Quantity set to %d\n", t.EmployeeID, t.LeaveType, t.Quantity)
			}
		} else {
			fmt.Printf("Ticket for employee %s type %s is sufficient (%d remaining)\n", t.EmployeeID, t.LeaveType, remaining)
		}
	}

	return nil
}