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

func JobVacancyRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	jobVacancyService := services.NewJobVacancyManagementService(database.DB)
	jobVacancyHandler := handlers.NewJobVacancyManagementHandler(jobVacancyService)

	jobVacancy := r.Group("/job-vacancy")
	jobVacancy.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		jobVacancy.GET(
			"/data",
			jobVacancyHandler.DataJobVacancyHandler,
			WithPermission("job-vacancy-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		jobVacancy.GET(
			"/data/:job_vacancy_id",
			jobVacancyHandler.DetailJobVacancyHandler,
			WithPermission("job-vacancy-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		jobVacancy.POST(
			"/create",
			jobVacancyHandler.CreateJobVacancyHandler,
			WithPermission("job-vacancy-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		jobVacancy.PUT(
			"/update/:job_vacancy_id",
			jobVacancyHandler.UpdateJobVacancyHandler,
			WithPermission("job-vacancy-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		jobVacancy.DELETE(
			"delete/:job_vacancy_id",
			jobVacancyHandler.DeleteJobVacancyHandler,
			WithPermission("job-vacancy-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
