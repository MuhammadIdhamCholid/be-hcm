package routes

import (
	"humadify/internal/middleware"
	"humadify/internal/pages/handlers"
	"humadify/internal/pages/services"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RoleAndPermissionRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {

	roleAndPermissionService := services.NewRoleAndPermissionService(db, enforcer)
	roleAndPermissionHandler := handlers.NewRoleAndPermissionHandler(roleAndPermissionService)

	roleAndPermission := r.Group("/role-permission")
	roleAndPermission.Use(
		middleware.JwtAuthMiddleware(),
		middleware.CheckProfileMiddleware(db),
	)
	{
		roleAndPermission.GET(
			"/data/permission",
			roleAndPermissionHandler.DataPermissionsHandler,
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		roleAndPermission.GET(
			"/data",
			roleAndPermissionHandler.DataRoleAndPermissionHandler,
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		roleAndPermission.GET(
			"/detail/:role_id",
			roleAndPermissionHandler.DetailRoleAndPermissionHandler,
			WithPermission("role-permission-management", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		roleAndPermission.POST(
			"/create",
			roleAndPermissionHandler.CreateRoleAndPermissionHandler,
			WithPermission("role-permission-management", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		roleAndPermission.PUT(
			"/update/:role_id",
			roleAndPermissionHandler.UpdateRoleAndPermissionHandler,
			WithPermission("role-permission-management", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		roleAndPermission.DELETE(
			"delete/:role_id",
			roleAndPermissionHandler.DeleteRoleAndPermissionHandler,
			WithPermission("role-permission-management", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
