package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Profile Service API
// @version 1.0
// @description Profile service for user profile management
// @host localhost:8083
// @BasePath /api/v1

// Profile represents a user profile
type Profile struct {
	ID        int    `json:"id" example:"1"`
	UserID    int    `json:"user_id" example:"1"`
	FirstName string `json:"first_name" example:"John"`
	LastName  string `json:"last_name" example:"Doe"`
	Bio       string `json:"bio" example:"Software Developer"`
	Avatar    string `json:"avatar" example:"https://example.com/avatar.jpg"`
	Phone     string `json:"phone" example:"+1234567890"`
	Address   string `json:"address" example:"123 Main St, City"`
}

// UpdateProfileRequest represents profile update request
type UpdateProfileRequest struct {
	FirstName string `json:"first_name" example:"John"`
	LastName  string `json:"last_name" example:"Doe"`
	Bio       string `json:"bio" example:"Software Developer"`
	Avatar    string `json:"avatar" example:"https://example.com/avatar.jpg"`
	Phone     string `json:"phone" example:"+1234567890"`
	Address   string `json:"address" example:"123 Main St, City"`
}

// @Summary Get user profile
// @Description Get profile information for a user
// @Tags profile
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} Profile
// @Failure 404 {object} map[string]string
// @Router /profile/{id} [get]
func getProfile(c *gin.Context) {
	// Mock profile data
	profile := Profile{
		ID:        1,
		UserID:    1,
		FirstName: "John",
		LastName:  "Doe",
		Bio:       "Software Developer",
		Avatar:    "https://example.com/avatar.jpg",
		Phone:     "+1234567890",
		Address:   "123 Main St, City",
	}
	c.JSON(http.StatusOK, profile)
}

// @Summary Update user profile
// @Description Update profile information for a user
// @Tags profile
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param profile body UpdateProfileRequest true "Profile update data"
// @Success 200 {object} Profile
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /profile/{id} [put]
func updateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mock profile update
	profile := Profile{
		ID:        1,
		UserID:    1,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Bio:       req.Bio,
		Avatar:    req.Avatar,
		Phone:     req.Phone,
		Address:   req.Address,
	}
	c.JSON(http.StatusOK, profile)
}

// @Summary Delete user profile
// @Description Delete profile information for a user
// @Tags profile
// @Param id path int true "User ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /profile/{id} [delete]
func deleteProfile(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// @Summary Upload profile avatar
// @Description Upload avatar image for user profile
// @Tags profile
// @Accept multipart/form-data
// @Produce json
// @Param id path int true "User ID"
// @Param avatar formData file true "Avatar image"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /profile/{id}/avatar [post]
func uploadAvatar(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Avatar uploaded successfully",
		"url":     "https://example.com/new-avatar.jpg",
	})
}

func main() {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "profile-go"})
	})

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "profile-go"})
		})
		v1.GET("/profile/:id", getProfile)
		v1.PUT("/profile/:id", updateProfile)
		v1.DELETE("/profile/:id", deleteProfile)
		v1.POST("/profile/:id/avatar", uploadAvatar)
	}

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(files.Handler))

	// Mock swagger.json endpoint
	r.GET("/swagger/doc.json", func(c *gin.Context) {
		swagger := map[string]interface{}{
			"openapi": "3.0.0",
			"info": map[string]interface{}{
				"title":       "Profile Service API",
				"description": "Profile service for user profile management",
				"version":     "1.0.0",
			},
			"servers": []map[string]interface{}{
				{"url": "http://localhost:8083/api/v1"},
			},
			"paths": map[string]interface{}{
				"/profile/{id}": map[string]interface{}{
					"get": map[string]interface{}{
						"tags":        []string{"profile"},
						"summary":     "Get user profile",
						"description": "Get profile information for a user",
						"parameters": []map[string]interface{}{
							{
								"name":     "id",
								"in":       "path",
								"required": true,
								"schema":   map[string]interface{}{"type": "integer"},
							},
						},
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Profile information",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/Profile",
										},
									},
								},
							},
						},
					},
					"put": map[string]interface{}{
						"tags":        []string{"profile"},
						"summary":     "Update user profile",
						"description": "Update profile information for a user",
						"parameters": []map[string]interface{}{
							{
								"name":     "id",
								"in":       "path",
								"required": true,
								"schema":   map[string]interface{}{"type": "integer"},
							},
						},
						"requestBody": map[string]interface{}{
							"required": true,
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/UpdateProfileRequest",
									},
								},
							},
						},
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Updated profile",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/Profile",
										},
									},
								},
							},
						},
					},
					"delete": map[string]interface{}{
						"tags":        []string{"profile"},
						"summary":     "Delete user profile",
						"description": "Delete profile information for a user",
						"parameters": []map[string]interface{}{
							{
								"name":     "id",
								"in":       "path",
								"required": true,
								"schema":   map[string]interface{}{"type": "integer"},
							},
						},
						"responses": map[string]interface{}{
							"204": map[string]interface{}{
								"description": "Profile deleted successfully",
							},
						},
					},
				},
				"/profile/{id}/avatar": map[string]interface{}{
					"post": map[string]interface{}{
						"tags":        []string{"profile"},
						"summary":     "Upload profile avatar",
						"description": "Upload avatar image for user profile",
						"parameters": []map[string]interface{}{
							{
								"name":     "id",
								"in":       "path",
								"required": true,
								"schema":   map[string]interface{}{"type": "integer"},
							},
						},
						"requestBody": map[string]interface{}{
							"required": true,
							"content": map[string]interface{}{
								"multipart/form-data": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"avatar": map[string]interface{}{
												"type":   "string",
												"format": "binary",
											},
										},
									},
								},
							},
						},
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Avatar uploaded successfully",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"type": "object",
											"properties": map[string]interface{}{
												"message": map[string]interface{}{"type": "string"},
												"url":     map[string]interface{}{"type": "string"},
											},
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
					"Profile": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"id":         map[string]interface{}{"type": "integer", "example": 1},
							"user_id":    map[string]interface{}{"type": "integer", "example": 1},
							"first_name": map[string]interface{}{"type": "string", "example": "John"},
							"last_name":  map[string]interface{}{"type": "string", "example": "Doe"},
							"bio":        map[string]interface{}{"type": "string", "example": "Software Developer"},
							"avatar":     map[string]interface{}{"type": "string", "example": "https://example.com/avatar.jpg"},
							"phone":      map[string]interface{}{"type": "string", "example": "+1234567890"},
							"address":    map[string]interface{}{"type": "string", "example": "123 Main St, City"},
						},
					},
					"UpdateProfileRequest": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"first_name": map[string]interface{}{"type": "string", "example": "John"},
							"last_name":  map[string]interface{}{"type": "string", "example": "Doe"},
							"bio":        map[string]interface{}{"type": "string", "example": "Software Developer"},
							"avatar":     map[string]interface{}{"type": "string", "example": "https://example.com/avatar.jpg"},
							"phone":      map[string]interface{}{"type": "string", "example": "+1234567890"},
							"address":    map[string]interface{}{"type": "string", "example": "123 Main St, City"},
						},
					},
				},
			},
		}
		c.JSON(http.StatusOK, swagger)
	})

	r.Run(":8083")
}
