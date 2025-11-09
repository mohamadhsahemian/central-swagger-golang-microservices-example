package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Health check for email service
func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "email-go"})
}

// @title Email Service API
// @version 1.0
// @description This is a sample email service API.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
func main() {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", health)

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", health)
		v1.POST("/send", sendEmail)
		v1.GET("/history", getHistory)
		v1.GET("/templates", getTemplates)
	}

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(files.Handler))

	r.Run(":8080")
}
