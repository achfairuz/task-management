package main

import (
	"task-management/config"
	_ "task-management/docs"
	"task-management/models"
	"task-management/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Task Management API
// @version 1.0
// @description API untuk mengelola tugas (task management) dengan autentikasi JWT.
// @termsOfService http://swagger.io/terms/

// @contact.name Task Management Support
// @contact.email support@task-management.local

// @license.name MIT

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	// Connect to the database
	config.ConnectDatabase()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Task{},
	)

	router := gin.Default()

	routes.SetupRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	port := ":8080"

	// Start the server
	// Start the server
	println("Server is running on port", port)
	println("Swagger documentation: http://localhost" + port + "/swagger/index.html")
	router.Run(port)
}
