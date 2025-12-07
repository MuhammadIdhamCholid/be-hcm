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
		// shift
		shift.GET(
			"/data",
			shiftHandler.DataShiftHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.GET(
			"/detail/:shift_id",
			shiftHandler.DetailShiftHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/create",
			shiftHandler.CreateShiftHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		// shift.PUT(
		// 	"/update/:shift_id",
		// 	shiftHandler.UpdateShiftHandler,
		// 	WithPermission("shift-management", "update"),
		// 	middleware.CasbinMiddleware(enforcer),
		// )
		shift.DELETE(
			"delete/:shift_id",
			shiftHandler.DeleteShiftHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)

		// attendance rule
		shift.GET(
			"/attendance-rule/data",
			shiftHandler.GetAttendanceRuleHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/attendance-rule/create",
			shiftHandler.CreateAttendanceRuleHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.PUT(
			"/attendance-rule/update/:attendance_rule_id",
			shiftHandler.UpdateAttendanceRuleHandler,
			WithPermission("shift-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.DELETE(
			"/attendance-rule/delete/:attendance_rule_id",
			shiftHandler.DeleteAttendanceRuleHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)

		// Assign shift
		shift.POST(
			"/assign-shift",
			shiftHandler.AssignShiftToEmployeesHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/switch-shift",
			shiftHandler.SwitchEmployeeShiftHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		shift.POST(
			"/:shift_id/remove-employees",
			shiftHandler.RemoveEmployeesFromShiftHandler,
			WithPermission("shift-management", "delete"), // akses untuk update shift
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
