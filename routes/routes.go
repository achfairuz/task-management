package routes

import (
	"task-management/controllers"
	"task-management/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	auth := router.Group("/api/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	taskGroup := router.Group("/api/tasks")
	taskGroup.Use(middlewares.AuthMiddleware())
	{
		taskGroup.POST("/", controllers.CreateTask)
		taskGroup.GET("/", controllers.GetTasks)
		taskGroup.GET("/:id", controllers.GetTask)
		taskGroup.PUT("/:id", controllers.UpdateTask)
		taskGroup.DELETE("/:id", controllers.DeleteTask)
	}
}
