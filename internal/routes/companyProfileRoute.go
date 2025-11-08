package routes

import (
	"humadify/config"
	"humadify/database"
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CompanyProfileRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	companyProfileService := services.NewCompanyProfileService(database.DB, &config.Cfg)
	companyProfileHandler := handlers.NewCompanyProfileHandler(companyProfileService)

	companyProfile := r.Group("/company-profile")
	companyProfile.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		companyProfile.GET(
			"/data",
			companyProfileHandler.DataCompanyProfileHandler,
			WithPermission("company-profile-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.PUT(
			"/update/picture",
			companyProfileHandler.UpdateCompanyPictureHandler,
			WithPermission("company-profile-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.PUT(
			"/update/company-information",
			companyProfileHandler.UpdateCompanyInformationHandler,
			WithPermission("company-profile-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.PUT(
			"/update/company-owner",
			companyProfileHandler.UpdateOwnerInformationHandler,
			WithPermission("company-profile-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.GET(
			"/data/document",
			companyProfileHandler.DataFilesCompanyHandler,
			WithPermission("company-profile-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.POST(
			"/create-document",
			companyProfileHandler.UploadCompanyDocumentHandler,
			WithPermission("company-profile-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		companyProfile.DELETE(
			"/document/:file_id",
			companyProfileHandler.DeleteCompanyDocumentHandler,
			WithPermission("company-profile-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
