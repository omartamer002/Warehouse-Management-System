package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/omartamer002/Warehouse-Management-System/handlers"
	"github.com/omartamer002/Warehouse-Management-System/utils"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		// Public Routes
		api.POST("/register", handlers.CreateUser)
		api.POST("/login", handlers.LoginUser)

		// Protected Routes
		protected := api.Group("/")
		protected.Use(utils.AuthMiddleware())
		{
			// User Listing (Protected)
			protected.GET("/users", handlers.GetUsers)

			// Stock Routes
			stocks := protected.Group("/stocks")
			{
				stocks.POST("/", handlers.CreateStock)
				stocks.GET("/", handlers.GetStocks)
				stocks.PUT("/:id", handlers.UpdateStock)
				stocks.DELETE("/:id", handlers.DeleteStock)
			}

			// Order Routes
			orders := protected.Group("/orders")
			{
				orders.POST("/", handlers.CreateOrder)
				orders.GET("/", handlers.GetOrders)
			}
		}
	}
}
