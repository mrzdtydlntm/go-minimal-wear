package controllers

import (
	"net/http"

	"minimal-wear/database"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
	db *database.DB
}

func NewHealthController(db *database.DB) *HealthController {
	return &HealthController{db: db}
}

// HealthCheck handles GET /
func (h *HealthController) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "API is running",
		"service": "minimal-wear",
	})
}

// TestDB handles GET /testdb
func (h *HealthController) TestDB(c *gin.Context) {
	if err := h.db.TestConnection(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Database connection failed",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Database connection successful",
	})
}
