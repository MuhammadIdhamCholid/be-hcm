package routes

import (
	"humadify/database"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/gin-gonic/gin"
)

func LandingPageRoutes(r *gin.RouterGroup) {
	landingPageService := services.NewApplicantService(database.DB)
	landingPageHandler := handlers.NewApplicantHandler(landingPageService)

	landingPage := r.Group("/landing-page")
	{
		landingPage.GET(
			"/data-job-vacancy",
			landingPageHandler.DataJobVacancyHandler,
		)
		landingPage.GET(
			"/detail-job-vacancy/:job_vacancy_id",
			landingPageHandler.DetailJobVacancyHandler,
		)
		landingPage.POST(
			"/create-applicant/:company_profile_id/:job_vacancy_id",
			landingPageHandler.CreateApplicantHandler,
		)
	}
}
