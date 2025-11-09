package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Health check
// @Description Check if the auth service is healthy
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-go"})
}

// Add health endpoint to auth-go service
func main() {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", health)

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", health)
		v1.POST("/login", login)
		v1.POST("/register", register)
		v1.GET("/validate", validate)
	}

	// ...existing code...
}
