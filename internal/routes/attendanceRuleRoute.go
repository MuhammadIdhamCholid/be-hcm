package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AttendanceRuleRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	attendanceRuleService := services.NewAttendanceRuleService(db)
	attendanceRuleHandler := handlers.NewAttendanceRuleHandler(attendanceRuleService)

	attendaceRule := r.Group("/attendance-rule")
	attendaceRule.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		// attendance rule
		attendaceRule.GET(
			"/data",
			attendanceRuleHandler.GetAttendanceRuleHandler,
			WithPermission("shift-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		attendaceRule.POST(
			"/create",
			attendanceRuleHandler.CreateAttendanceRuleHandler,
			WithPermission("shift-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		attendaceRule.PUT(
			"/update/:attendance_rule_id",
			attendanceRuleHandler.UpdateAttendanceRuleHandler,
			WithPermission("shift-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		attendaceRule.DELETE(
			"/delete/:attendance_rule_id",
			attendanceRuleHandler.DeleteAttendanceRuleHandler,
			WithPermission("shift-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
