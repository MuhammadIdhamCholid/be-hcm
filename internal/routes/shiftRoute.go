package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ShiftRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	shiftService := services.NewShiftService(db)
	shiftHandler := handlers.NewShiftHandler(shiftService)

	shift := r.Group("/shift")
	shift.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		shift.GET(
			"/work-days",
			shiftHandler.GetWorkDaysHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.GET(
			"/data",
			shiftHandler.DataShiftHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/create",
			shiftHandler.CreateShiftHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.DELETE(
			"/delete/:shift_id",
			shiftHandler.DeleteShiftHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)


		// rolling shift rule
		shift.POST(
			"/rolling-shift-rules/data",
			shiftHandler.GetRollingShiftRulesHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/rolling-shift-rules/create",
			shiftHandler.CreateRollingShiftRuleHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.PUT(
			"/rolling-shift-rules/update/:rule_id",
			shiftHandler.UpdateRollingShiftRuleHandler,
			WithPermission("shift-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.DELETE(
			"/rolling-shift-rules/delete/:rule_id",
			shiftHandler.DeleteRollingShiftRuleHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
