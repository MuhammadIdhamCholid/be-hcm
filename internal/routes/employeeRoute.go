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

func EmployeeRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {


	employeeManagementService := services.NewEmployeeManagementService(db, enforcer)
	employeeManagementHandler := handlers.NewEmployeeManagementHandler(employeeManagementService)

	employeeProfileService := services.NewEmployeeProfileService(database.DB)
	employeeProfileHandler := handlers.NewEmployeeProfileHandler(employeeProfileService)

	employeeProfile := r.Group("/employee-profile")
	employeeProfile.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		employeeProfile.GET(
			"/data",
			employeeProfileHandler.DataEmployeeProfileHandler,
			WithPermission("employee", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employeeProfile.PUT(
			"/update",
			employeeProfileHandler.UpdateEmployeeProfileHandler,
			WithPermission("employee", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

	employee := r.Group("/employee-management")
	employee.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		employee.GET(
			"/data",
			employeeManagementHandler.DataEmployeesHandler,
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.GET(
			"/template",
			employeeManagementHandler.GenerateEmployeeTemplateHandler,
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.GET(
			"/import",
			employeeManagementHandler.ImportEmployeesHandler,
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.GET(
			"/export",
			employeeManagementHandler.ExportEmployeesHandler,
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.GET(
			"/detail/:employee_id",
			employeeManagementHandler.DetailEmployeeHandler,
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.POST(
			"/create",
			employeeManagementHandler.CreateEmployeeHandler,
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.PUT(
			"/update/:employee_id",
			employeeManagementHandler.UpdateEmployeeHandler,
			WithPermission("employee-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		employee.DELETE(
			"delete/:employee_id",
			employeeManagementHandler.DeleteEmployeeHandler,
			WithPermission("employee-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)

	}

}
