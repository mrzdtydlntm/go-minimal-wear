package routes

import (
	"minimal-wear/controllers"
	"minimal-wear/database"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(db *database.DB) *gin.Engine {
	router := gin.Default()

	// Initialize controllers
	healthController := controllers.NewHealthController(db)

	// Routes
	router.GET("/", healthController.HealthCheck)
	router.GET("/testdb", healthController.TestDB)

	return router
}
