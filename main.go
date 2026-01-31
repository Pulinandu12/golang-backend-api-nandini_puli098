package main

import (
	"github.com/gin-gonic/gin"

	"golang-backend-api/config"
	"golang-backend-api/models"
	"golang-backend-api/routes"
)

func main() {
	router := gin.Default()

	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{})

	routes.SetupRoutes(router)

	router.Run(":8080")
}
