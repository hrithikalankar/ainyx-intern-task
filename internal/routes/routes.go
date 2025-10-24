package routes

import (
	"github.com/gin-gonic/gin"
	"project1/internal/handler"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	// Health check route
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "User API Server is running",
		})
	})

	// User routes
	router.POST("/users", handler.CreateUser)
	router.GET("/users/:id", handler.GetUserByID)
	router.PUT("/users/:id", handler.UpdateUser)
	router.DELETE("/users/:id", handler.DeleteUser)
	router.GET("/users", handler.ListUsers)

	return router
}