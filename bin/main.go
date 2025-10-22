package main

import (
	"fmt"
	"log"

	"minimal-wear/config"
	"minimal-wear/database"
	"minimal-wear/routes"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := database.NewDB(cfg)
	defer db.Close()

	// Setup routes
	router := routes.SetupRoutes(db)

	// Start server
	address := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	log.Printf("Server starting on %s", address)

	if err := router.Run(address); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
