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

func WorkPlanAndTaskRoutes(r *gin.RouterGroup, enforcer *casbin.Enforcer, db *gorm.DB) {
	workPlanAndTaskService := services.NewWorkPlanAndWorkTaskService(database.DB)
	workPlanAndTaskHandler := handlers.NewWorkPlanAndWorkTaskHandler(workPlanAndTaskService)

	workPlan := r.Group("/work-plan")
	workPlan.Use(
		middleware.JwtAuthMiddleware(), 
		middleware.CheckProfileMiddleware(db),
	)
	{
		workPlan.GET(
			"/data",
			workPlanAndTaskHandler.DataWorkPlanHandler,
			WithPermission("work-plan-and-work-task", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workPlan.GET(
			"/details/:work_plan_id",
			workPlanAndTaskHandler.DetailWorkPlanHandler,
			WithPermission("work-plan-and-work-task", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workPlan.POST(
			"/create",
			workPlanAndTaskHandler.CreateWorkPlanHandler,
			WithPermission("work-plan-and-work-task", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		workPlan.PUT(
			"/update/:work_plan_id",
			workPlanAndTaskHandler.UpdateWorkPlanHandler,
			WithPermission("work-plan-and-work-task", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		workPlan.DELETE(
			"delete/:work_plan_id",
			workPlanAndTaskHandler.DeleteWorkPlanHandler,
			WithPermission("work-plan-and-work-task", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

	workTask := r.Group("/task")
	workTask.Use(middleware.JwtAuthMiddleware(), middleware.CheckProfileMiddleware(db), middleware.CasbinMiddleware(enforcer))
	{
		workTask.GET(
			"/data/:work_plan_id",
			workPlanAndTaskHandler.DataWorkTasksHandler,
			WithPermission("work-plan-and-work-task", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workTask.GET(
			"/details/:work_plan_id/:task_id",
			workPlanAndTaskHandler.DeleteWorkTaskHandler,
			WithPermission("work-plan-and-work-task", "read"),
			middleware.CasbinMiddleware(enforcer),
		)
		workTask.POST(
			"/create/:work_plan_id",
			workPlanAndTaskHandler.CreateWorkTaskHandler,
			WithPermission("work-plan-and-work-task", "create"),
			middleware.CasbinMiddleware(enforcer),
		)
		workTask.PUT(
			"/update/:work_plan_id/:task_id",
			workPlanAndTaskHandler.UpdateWorkTaskHandler,
			WithPermission("work-plan-and-work-task", "update"),
			middleware.CasbinMiddleware(enforcer),
		)
		workTask.DELETE(
			"delete/:work_plan_id/:task_id",
			workPlanAndTaskHandler.DeleteWorkTaskHandler,
			WithPermission("work-plan-and-work-task", "delete"),
			middleware.CasbinMiddleware(enforcer),
		)
	}

}
