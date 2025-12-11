package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AssignShiftRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	assignShiftService := services.NewAssignShiftService(db)
	assignShiftHandler := handlers.NewAssignShiftHandler(assignShiftService)

	assignShift := r.Group("/shift")
	assignShift.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		assignShift.POST(
			"/assign-shift",
			assignShiftHandler.AssignShiftToEmployeesHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		assignShift.POST(
			"/switch-shift",
			assignShiftHandler.SwitchShiftForEmployeesHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		assignShift.POST(
			"/remove-employees",
			assignShiftHandler.RemoveEmployeeFromShiftHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
		assignShift.GET(
			"/assigments",
			assignShiftHandler.GetAllShiftAssignmentsHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
