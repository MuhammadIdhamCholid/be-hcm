package routes

import (
	"time"

	"hcmosi-backend/config"
	"hcmosi-backend/database"

	attendanceHandlers "hcmosi-backend/internal/handler/attendance"
	authHandlers "hcmosi-backend/internal/handler/auth"
	companyHandlers "hcmosi-backend/internal/handler/company"
	employeeHandlers "hcmosi-backend/internal/handler/employee"
	roleHandlers "hcmosi-backend/internal/handler/role_permissions"
	workLeaveHandlers "hcmosi-backend/internal/handler/work_leave"
	attendanceServices "hcmosi-backend/internal/services/attendance"
	authServices "hcmosi-backend/internal/services/auth"
	companyServices "hcmosi-backend/internal/services/company"
	employeeServices "hcmosi-backend/internal/services/employee"
	roleServices "hcmosi-backend/internal/services/role_permissions"
	workLeaveServices "hcmosi-backend/internal/services/work_leave"

	"hcmosi-backend/internal/middleware"

	_ "hcmosi-backend/docs"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, enforcer *casbin.Enforcer) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://192.168.100.9:5173", "https://192.168.100.17:5173", "https://192.168.100.102"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	authService := authServices.NewAuthService(database.RedisClient, database.FirebaseAuthClient, db)
	authHandler := authHandlers.NewAuthHandler(authService, enforcer)

	passwordService := authServices.NewForgotPasswordService(database.DB)
	passwordHandler := authHandlers.NewForgotPasswordHandler(passwordService)

	completeProfileService := authServices.NewCompleteProfileService(database.DB)
	completeProfileHandler := authHandlers.NewCompleteProfileHandler(completeProfileService, enforcer)

	roleService := roleServices.NewRoleService(database.DB, enforcer)
	roleHandler := roleHandlers.NewRoleHandler(roleService)

	employeeService := employeeServices.NewEmployeeService(database.DB, enforcer)
	employeeHandler := employeeHandlers.NewEmployeeHandler(employeeService)

	companyService := companyServices.NewCompanyService(database.DB, &config.Cfg)
	companyHandler := companyHandlers.NewCompanyHandler(companyService)

	attendanceService := attendanceServices.NewAttendanceService(database.DB)
	attendanceHandler := attendanceHandlers.NewAttendanceHandler(attendanceService)

	workLeaveService := workLeaveServices.NewWorkLeaveService(database.DB)
	workLeaveHandler := workLeaveHandlers.NewWorkLeaveHandler(workLeaveService)

	// logService := services.NewLogService(database.DB)
	// logHandler := handlers.NewLogHandler(logService)

	// ! ====== Auth Routes ======
	auth := r.Group("/api")
	{
		auth.POST(
			"/oauth", authHandler.OAuthLoginHandler,
		)
		auth.POST(
			"/login",
			authHandler.LoginManualHandler,
		)
		auth.POST(
			"/verify-otp/:user_id",
			authHandler.VerifyOTPHandler,
		)
		auth.POST(
			"/resend-otp/:user_id",
			authHandler.ResendOTPHandler,
		)
		auth.POST(
			"/forgot-password",
			passwordHandler.ForgotPasswordHandler,
		)
		auth.POST(
			"/verify-otp-forgot-password/:user_id",
			passwordHandler.VerifyOTPForgotPasswordHandler,
		)
		auth.POST(
			"/resend-otp-forgot-password/:user_id",
			passwordHandler.ResendOTPForgotPasswordHandler,
		)
		auth.POST(
			"/reset-password/:token",
			passwordHandler.ResetPasswordHandler,
		)
	}

	// ! ====== Complete Profile Routes ======
	authProtected := r.Group("/api")
	authProtected.Use(middleware.JwtAuthMiddleware())
	{
		authProtected.POST(
			"/complete-profile/:user_id",
			completeProfileHandler.CompleteProfileHandler,
		)
	}

	// ! ====== Protected Routes ======
	protected := r.Group("/api")
	protected.Use(middleware.JwtAuthMiddleware(), middleware.CheckProfileMiddleware(database.DB))
	{

		protected.POST(
			"/logout",
			authHandler.LogoutHandler,
		)

		// protected.GET("/me", dashboardHandler.GetMeHandler)
		// // ? ====== Dashboard Routes ======
		// protected.GET("/dashboard",
		// 	WithPermission("dashboard", "read"),
		// 	middleware.CasbinMiddleware(enforcer),
		// 	logHandler.GetLogsHandler,
		// )

		// ? ====== Role Routes ======
		protected.GET(
			"/role-and-permissions/search",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.SearchRolesHandler,
		)
		protected.GET(
			"/role-and-permissions",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.GetAllRolesHandler,
		)
		protected.GET(
			"/permissions",
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.GetAllPermissionsHandler,
		)
		protected.POST(
			"/role-and-permissions",
			WithPermission("role-permission-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.CreateRoleHandler,
		)
		protected.PUT(
			"/role-and-permissions/:id",
			WithPermission("role-permission-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.UpdateRoleHandler,
		)
		protected.DELETE(
			"/role-and-permissions/:id",
			WithPermission("role-role-permission-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			roleHandler.DeleteRoleHandler,
		)

		// ? ===== Employee Routes ======
		protected.GET(
			"/employees/search",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.SearchEmployeesHandler,
		)
		protected.GET(
			"/employees",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.GetAllEmployeesHandler,
		)
		protected.POST(
			"/employee/import",
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.ImportEmployeesHandler,
		)
		protected.GET(
			"/employee/export",
			WithPermission("employee-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.ExportEmployeesHandler,
		)
		protected.GET(
			"/employee/template",
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.DownloadEmployeeTemplateHandler,
		)
		protected.POST(
			"/employee",
			WithPermission("employee-management", "create"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.CreateEmployeeHandler,
		)
		protected.PUT(
			"companies/:company_id/employee/:employee_id",
			WithPermission("employee-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.UpdateEmployeeHandler,
		)
		protected.DELETE(
			"/employee/:id",
			WithPermission("employee-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.SoftDeleteEmployeeHandler,
		)
		protected.DELETE(
			"/employee/:id/permanent",
			WithPermission("employee-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
			employeeHandler.HardDeleteEmployeeHandler,
		)

		// ? ===== Company Routes ======
		protected.GET(
			"/company/profile",
			WithPermission("company-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			companyHandler.GetCompanyProfileHandler,
		)
		protected.PUT(
			"/api/company/location",
			WithPermission("company-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			companyHandler.UpdateCompanyLocationHandler,
		)
		protected.PUT(
			"/company/:id",
			WithPermission("company-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			companyHandler.UpdateCompanyHandler,
		)

		// ? ===== Attendance Routes ======
		protected.POST(
			"/check-in",
			WithPermission("attendance", "create"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.CheckInHandler,
		)
		protected.POST(
			"/check-out",
			WithPermission("attendance", "create"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.CheckOutHandler,
		)
		protected.GET(
			"/data-attendance",
			WithPermission("attendance-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.GetAllAttendancesHandler,
		)
		protected.GET(
			"/my-attendance",
			WithPermission("attendance", "read"),
			middleware.CasbinMiddleware(enforcer),
			attendanceHandler.GetUserAttendancesHandler,
		)

		// ? ===== Leave Request Routes ======
		protected.POST(
			"/work-leave",
			WithPermission("work-leave", "create"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.CreateLeaveRequestHandler,
		)
		protected.GET(
			"/my-work-leave",
			WithPermission("work-leave", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.GetDataLeaveByUserHandler,
		)
		protected.PUT(
			"/work-leave/:id/review",
			WithPermission("work-leave-management", "update"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.ReviewLeaveRequestHandler,
		)
		protected.GET(
			"/work-leave-data",
			WithPermission("work-leave-management", "read"),
			middleware.CasbinMiddleware(enforcer),
			workLeaveHandler.GetDataAllLeaveRequestHandler,
		)
	}
	return r
}

func WithPermission(obj, act string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("obj", obj)
		c.Set("act", act)
		c.Next()
	}
}
