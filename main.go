package main

import (
	"central-swagger/config"
	"central-swagger/swagger"
	"log"
	"os"
)

func main() {
	// Initialize the central swagger server
	server := swagger.NewCentralSwaggerServer()

	// Try to load configuration from file, fallback to hardcoded values
	if cfg, err := config.LoadConfig("config.yaml"); err == nil {
		log.Println("✅ Loaded configuration from config.yaml")
		for _, svc := range cfg.Microservices {
			if svc.Enabled {
				server.AddMicroservice(svc.Name, svc.BaseURL, svc.SwaggerPath)
				log.Printf("📝 Registered microservice: %s (%s)", svc.Name, svc.BaseURL)
			}
		}
	} else {
		log.Println("⚠️  Could not load config file, using default configuration")
		// Add microservices configuration (fallback)
		server.AddMicroservice("auth-go", "http://localhost:8081", "/swagger/doc.json")
		server.AddMicroservice("email-go", "http://localhost:8082", "/swagger/doc.json")
		server.AddMicroservice("profile-go", "http://localhost:8083", "/swagger/doc.json")
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start the server
	log.Printf("🚀 Starting Central Swagger UI on :%s", port)
	log.Printf("🌐 Access the UI at: http://localhost:%s", port)
	log.Printf("🎛️  Custom UI at: http://localhost:%s/ui", port)
	log.Printf("📊 Health check at: http://localhost:%s/health", port)

	if err := server.Start(":" + port); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
