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

func WorkLeaveRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	workLeaveService := services.NewWorkLeaveService(database.DB, &config.Cfg)
	workLeaveHandler := handlers.NewWorkLeaveHandler(workLeaveService)

	workLeaveManagementService := services.NewWorkLeaveManagementService(database.DB, &config.Cfg)
	workLeaveManagementHandler := handlers.NewWorkLeaveManagementHandler(workLeaveManagementService)

	workLeaveManagement := r.Group("/work-leave-management")
	workLeaveManagement.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		workLeaveManagement.GET(
			"/data",
			workLeaveManagementHandler.DataWorkLeavesHandler,
			WithPermission("work-leave-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workLeaveManagement.PUT(
			"/approved/:work_leave_id",
			workLeaveManagementHandler.ApproveOrRejectWorkLeaveHandler,
			WithPermission("work-leave-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		workLeaveManagement.GET(
			"/detail/:work_leave_id",
			workLeaveManagementHandler.DetailWorkLeaveHandler,
			WithPermission("attendance-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

	workLeave := r.Group("/work-leave")
	workLeave.Use(
		middleware.JwtAuthMiddleware(), 
		middleware.CheckProfileMiddleware(db), 
	)
	{
		workLeave.GET(
			"/leave-balance/:employee_id",
			workLeaveHandler.DataLeaveTicketEmployeeHandler,
			WithPermission("work-leave", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workLeave.GET(
			"/history/:employee_id",
			workLeaveHandler.HistoryWorkLeaveEmployeeHandler,
			WithPermission("work-leave", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workLeave.POST(
			"/:employee_id/create",
			workLeaveHandler.CreateWorkLeaveHandler,
			WithPermission("work-leave", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
