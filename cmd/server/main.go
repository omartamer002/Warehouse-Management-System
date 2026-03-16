package main

import (
	"github.com/gin-gonic/gin"
	"github.com/omartamer002/Warehouse-Management-System/database"
	"github.com/omartamer002/Warehouse-Management-System/routes"
)

func main() {
	// Initialize Database (using data/ directory for persistence in Docker)
	database.InitDB("./data/warehouse.db")
	defer database.DB.Close()

	// Initialize Router
	router := gin.Default()

	// Setup Routes
	routes.SetupRoutes(router)

	// API Health Check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "up",
		})
	})

	// Run Server
	router.Run(":8080")
}