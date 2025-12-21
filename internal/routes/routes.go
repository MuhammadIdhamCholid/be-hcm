package routes

import (
	"humadify/internal/dto"
	"net/http"
	"time"

	_ "humadify/docs"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func WithPermission(obj, act string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("obj", obj)
		c.Set("act", act)
		c.Next()
	}
}

func SetupRouter(db *gorm.DB, enforcer *casbin.Enforcer) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://humadify.oemahsolution.com","http://192.168.100.9:5173", "https://192.168.100.17:5173", "https://192.168.100.102", "http://localhost:5173"},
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
		c.JSON(http.StatusOK, dto.Success{
			Message: "API is healthy",
		})
	})

	api := r.Group("/api")

	LandingPageRoutes(api)
	AuthenticationRoutes(api, enforcer, db)
	DepartmentRoutes(api, enforcer, db)
	RoleAndPermissionRoutes(api, enforcer, db)
	AttendanceRuleRoutes(api, enforcer, db)
	AssignShiftRoutes(api, enforcer, db)
	ShiftRoutes(api, enforcer, db)
	EmployeeRoutes(api, enforcer, db)
	WorkLeaveRoutes(api, enforcer, db)
	AttendanceRoutes(api, enforcer, db)
	WorkPlanAndTaskRoutes(api, enforcer, db)
	JobVacancyRoutes(api, enforcer, db)
	ApplicantRoutes(api, enforcer, db)
	CompanyProfileRoutes(api, enforcer, db)

	return r
}
