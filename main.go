package main

import (
	"task-management/config"
	"task-management/models"
	"task-management/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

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
	port := ":8080"

	// Start the server
	println("Server is running on port", port)
	router.Run(port)
}
