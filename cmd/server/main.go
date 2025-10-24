package main

import (
	"fmt"
	"log"
	
	"project1/configs"
	"project1/internal/repository"
	"project1/internal/routes"
)

func main() {
	// Load configuration
	cfg := configs.LoadConfig()
	
	// Initialize database
	fmt.Println("🔄 Initializing database...")
	if err := repository.InitDB(cfg); err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}
	defer repository.CloseDB()
	
	// Setup routes
	router := routes.SetupRouter()
	
	// Start server
	fmt.Printf("🚀 Server starting on port %s\n", cfg.ServerPort)
	log.Printf("Database path: %s\n", cfg.DBPath)
	
	fmt.Println("✅ Server is ready! Press Ctrl+C to stop.")
	
	// Start the server with error handling
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}