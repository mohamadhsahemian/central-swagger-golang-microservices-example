package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Auth Service API
// @version 1.0
// @description Authentication service for user management
// @host localhost:8081
// @BasePath /api/v1

// User represents a user in the system
type User struct {
	ID       int    `json:"id" example:"1"`
	Username string `json:"username" example:"john_doe"`
	Email    string `json:"email" example:"john@example.com"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username" example:"john_doe"`
	Password string `json:"password" example:"password123"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User  User   `json:"user"`
}

// @Summary Login user
// @Description Authenticate user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mock authentication
	if req.Username == "admin" && req.Password == "password" {
		response := LoginResponse{
			Token: "mock-jwt-token",
			User: User{
				ID:       1,
				Username: req.Username,
				Email:    "admin@example.com",
			},
		}
		c.JSON(http.StatusOK, response)
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
}

// @Summary Register user
// @Description Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param user body User true "User information"
// @Success 201 {object} User
// @Failure 400 {object} map[string]string
// @Router /register [post]
func register(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mock user creation
	user.ID = 1
	c.JSON(http.StatusCreated, user)
}

// @Summary Validate token
// @Description Validate JWT token
// @Tags auth
// @Security Bearer
// @Produce json
// @Success 200 {object} User
// @Failure 401 {object} map[string]string
// @Router /validate [get]
func validate(c *gin.Context) {
	// Mock validation
	user := User{
		ID:       1,
		Username: "admin",
		Email:    "admin@example.com",
	}
	c.JSON(http.StatusOK, user)
}

func main() {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-go"})
	})

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "auth-go"})
		})
		v1.POST("/login", login)
		v1.POST("/register", register)
		v1.GET("/validate", validate)
	}

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(files.Handler))

	// Mock swagger.json endpoint
	r.GET("/swagger/doc.json", func(c *gin.Context) {
		swagger := map[string]interface{}{
			"openapi": "3.0.0",
			"info": map[string]interface{}{
				"title":       "Auth Service API",
				"description": "Authentication service for user management",
				"version":     "1.0.0",
			},
			"servers": []map[string]interface{}{
				{"url": "http://localhost:8081/api/v1"},
			},
			"paths": map[string]interface{}{
				"/login": map[string]interface{}{
					"post": map[string]interface{}{
						"tags":        []string{"auth"},
						"summary":     "Login user",
						"description": "Authenticate user with username and password",
						"requestBody": map[string]interface{}{
							"required": true,
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/LoginRequest",
									},
								},
							},
						},
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Successful login",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/LoginResponse",
										},
									},
								},
							},
						},
					},
				},
				"/register": map[string]interface{}{
					"post": map[string]interface{}{
						"tags":        []string{"auth"},
						"summary":     "Register user",
						"description": "Register a new user",
						"requestBody": map[string]interface{}{
							"required": true,
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/User",
									},
								},
							},
						},
						"responses": map[string]interface{}{
							"201": map[string]interface{}{
								"description": "User created successfully",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/User",
										},
									},
								},
							},
						},
					},
				},
				"/validate": map[string]interface{}{
					"get": map[string]interface{}{
						"tags":        []string{"auth"},
						"summary":     "Validate token",
						"description": "Validate JWT token",
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Token is valid",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/User",
										},
									},
								},
							},
						},
					},
				},
			},
			"components": map[string]interface{}{
				"schemas": map[string]interface{}{
					"User": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"id":       map[string]interface{}{"type": "integer", "example": 1},
							"username": map[string]interface{}{"type": "string", "example": "john_doe"},
							"email":    map[string]interface{}{"type": "string", "example": "john@example.com"},
						},
					},
					"LoginRequest": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"username": map[string]interface{}{"type": "string", "example": "john_doe"},
							"password": map[string]interface{}{"type": "string", "example": "password123"},
						},
					},
					"LoginResponse": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"token": map[string]interface{}{"type": "string", "example": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."},
							"user":  map[string]interface{}{"$ref": "#/components/schemas/User"},
						},
					},
				},
			},
		}
		c.JSON(http.StatusOK, swagger)
	})

	r.Run(":8081")
}
