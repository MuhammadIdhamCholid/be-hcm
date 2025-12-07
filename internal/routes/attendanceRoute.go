package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AttendanceRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	attendanceManagementService := services.NewAttendanceManagementService(db)
	attendanceManagementHandler := handlers.NewAttendanceManagementHandler(attendanceManagementService)

	attendanceService := services.NewAttendanceService(db, &services.ShiftService{})
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)

	attendance := r.Group("/attendance")
	attendance.Use(
		middleware.JwtAuthMiddleware(), 
		middleware.CheckProfileMiddleware(db), 
	)
	{
		// ATTENDANCE MANAGEMENT
		attendance.GET(
			"/data",
			attendanceManagementHandler.DataAttendanceHandler,
			WithPermission("attendance-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		// attendance.GET(
		// 	"/detail/:attendance_id",
		// 	attendanceManagementHandler.GetAttendanceDetailHandler,
		// 	WithPermission("attendance-management", "read"),
		// )
		// attendance.GET(
		// 	"/search",
		// 	attendanceManagementHandler.SearchAttendanceHandler,
		// 	WithPermission("attendance-management", "read"),
		// 	middleware.CasbinMiddleware(enforcer),
		// )
		// attendance.GET(
		// 	"/filter-month",
		// 	attendanceManagementHandler.FilterAttendanceByMonthHandler,
		// 	WithPermission("attendance-management", "read"),
		// 	middleware.CasbinMiddleware(enforcer),
		// )
		// attendance.GET(
		// 	"/download",
		// 	attendanceManagementHandler.DownloadAttendancesHandler,
		// 	WithPermission("attendance-management", "read"),
		// 	middleware.CasbinMiddleware(enforcer),
		// )

		// ATTENDANCE
		attendance.POST(
			"/create",
			attendanceHandler.CreateAttendanceHandler,
			WithPermission("attendance", "create"),
			// middleware.AttendanceRuleMiddleware(db),
			middleware.CasbinMiddleware(enforcer),
		)
		attendance.GET(
			"/:employee_id/history",
			attendanceHandler.HistoryAttendanceHandler,
			WithPermission("attendance", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
