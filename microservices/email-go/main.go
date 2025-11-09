package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Email Service API
// @version 1.0
// @description Email service for sending notifications
// @host localhost:8082
// @BasePath /api/v1

// Email represents an email message
type Email struct {
	ID      int    `json:"id" example:"1"`
	To      string `json:"to" example:"user@example.com"`
	Subject string `json:"subject" example:"Welcome"`
	Body    string `json:"body" example:"Welcome to our service!"`
	Status  string `json:"status" example:"sent"`
}

// SendEmailRequest represents email sending request
type SendEmailRequest struct {
	To       string `json:"to" example:"user@example.com"`
	Subject  string `json:"subject" example:"Welcome"`
	Body     string `json:"body" example:"Welcome to our service!"`
	Template string `json:"template,omitempty" example:"welcome"`
}

// @Summary Send email
// @Description Send an email to specified recipient
// @Tags email
// @Accept json
// @Produce json
// @Param email body SendEmailRequest true "Email details"
// @Success 200 {object} Email
// @Failure 400 {object} map[string]string
// @Router /send [post]
func sendEmail(c *gin.Context) {
	var req SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mock email sending
	email := Email{
		ID:      1,
		To:      req.To,
		Subject: req.Subject,
		Body:    req.Body,
		Status:  "sent",
	}
	c.JSON(http.StatusOK, email)
}

// @Summary Get email history
// @Description Get list of sent emails
// @Tags email
// @Produce json
// @Success 200 {array} Email
// @Router /history [get]
func getHistory(c *gin.Context) {
	emails := []Email{
		{ID: 1, To: "user1@example.com", Subject: "Welcome", Body: "Welcome message", Status: "sent"},
		{ID: 2, To: "user2@example.com", Subject: "Reset Password", Body: "Reset your password", Status: "sent"},
	}
	c.JSON(http.StatusOK, emails)
}

// @Summary Get email templates
// @Description Get available email templates
// @Tags email
// @Produce json
// @Success 200 {array} map[string]string
// @Router /templates [get]
func getTemplates(c *gin.Context) {
	templates := []map[string]string{
		{"name": "welcome", "description": "Welcome email template"},
		{"name": "reset_password", "description": "Password reset template"},
	}
	c.JSON(http.StatusOK, templates)
}

func main() {
	r := gin.Default()

	// Health endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "email-go"})
	})

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "email-go"})
		})
		v1.POST("/send", sendEmail)
		v1.GET("/history", getHistory)
		v1.GET("/templates", getTemplates)
	}

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(files.Handler))

	// Mock swagger.json endpoint
	r.GET("/swagger/doc.json", func(c *gin.Context) {
		swagger := map[string]interface{}{
			"openapi": "3.0.0",
			"info": map[string]interface{}{
				"title":       "Email Service API",
				"description": "Email service for sending notifications",
				"version":     "1.0.0",
			},
			"servers": []map[string]interface{}{
				{"url": "http://localhost:8082/api/v1"},
			},
			"paths": map[string]interface{}{
				"/send": map[string]interface{}{
					"post": map[string]interface{}{
						"tags":        []string{"email"},
						"summary":     "Send email",
						"description": "Send an email to specified recipient",
						"requestBody": map[string]interface{}{
							"required": true,
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/SendEmailRequest",
									},
								},
							},
						},
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Email sent successfully",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"$ref": "#/components/schemas/Email",
										},
									},
								},
							},
						},
					},
				},
				"/history": map[string]interface{}{
					"get": map[string]interface{}{
						"tags":        []string{"email"},
						"summary":     "Get email history",
						"description": "Get list of sent emails",
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "List of emails",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"$ref": "#/components/schemas/Email",
											},
										},
									},
								},
							},
						},
					},
				},
				"/templates": map[string]interface{}{
					"get": map[string]interface{}{
						"tags":        []string{"email"},
						"summary":     "Get email templates",
						"description": "Get available email templates",
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "List of templates",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"type": "array",
											"items": map[string]interface{}{
												"type": "object",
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
					"Email": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"id":      map[string]interface{}{"type": "integer", "example": 1},
							"to":      map[string]interface{}{"type": "string", "example": "user@example.com"},
							"subject": map[string]interface{}{"type": "string", "example": "Welcome"},
							"body":    map[string]interface{}{"type": "string", "example": "Welcome to our service!"},
							"status":  map[string]interface{}{"type": "string", "example": "sent"},
						},
					},
					"SendEmailRequest": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"to":       map[string]interface{}{"type": "string", "example": "user@example.com"},
							"subject":  map[string]interface{}{"type": "string", "example": "Welcome"},
							"body":     map[string]interface{}{"type": "string", "example": "Welcome to our service!"},
							"template": map[string]interface{}{"type": "string", "example": "welcome"},
						},
					},
				},
			},
		}
		c.JSON(http.StatusOK, swagger)
	})

	r.Run(":8082")
}
