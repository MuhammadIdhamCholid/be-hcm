package routes

import (
	"humadify/database"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ApplicantRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	applicanManagementService := services.NewApplicantManagementService(database.DB)
	applicantManagementHandler := handlers.NewApplicantManagementHandler(applicanManagementService)

	applicantManagement := r.Group("/applicant-management")
	applicantManagement.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		applicantManagement.GET(
			"/data",
			applicantManagementHandler.DataApplicantHandler,
			WithPermission("applicant-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		applicantManagement.GET(
			"/detail/:applicant_id",
			applicantManagementHandler.DetailApplicantHandler,
			WithPermission("applicant-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		applicantManagement.PUT(
			"/approved/:applicant_id",
			applicantManagementHandler.UpdateApplicantStatusHandler,
			WithPermission("applicant-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
	}
}
