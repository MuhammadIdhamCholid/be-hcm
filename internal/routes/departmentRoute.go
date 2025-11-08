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

func DepartmentRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	departmentService := services.NewDepartmentService(database.DB)
	departmentHandler := handlers.NewDepartmentHandler(departmentService)

	department := r.Group("/department")
	department.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		department.GET(
			"/data",
			departmentHandler.DataDepartmentHandler,
			WithPermission("department-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		department.POST(
			"/create",
			departmentHandler.CreateDepartmentHandler,
			WithPermission("department-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		department.PUT(
			"/update/:department_id",
			departmentHandler.UpdateDepartmentHandler,
			WithPermission("department-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		department.DELETE(
			"delete/:department_id",
			departmentHandler.DeleteDepartmentHandler,
			WithPermission("department-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
