package swagger

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Microservice represents a single microservice configuration
type Microservice struct {
	Name        string `json:"name" yaml:"name"`
	BaseURL     string `json:"base_url" yaml:"base_url"`
	SwaggerPath string `json:"swagger_path" yaml:"swagger_path"`
	Health      bool   `json:"health" yaml:"health"`
}

// CentralSwaggerServer manages the central swagger UI
type CentralSwaggerServer struct {
	microservices map[string]*Microservice
	mutex         sync.RWMutex
	router        *gin.Engine
	httpClient    *http.Client
}

// SwaggerSpec represents the swagger specification structure
type SwaggerSpec struct {
	Swagger     string                 `json:"swagger,omitempty"`
	OpenAPI     string                 `json:"openapi,omitempty"`
	Info        map[string]interface{} `json:"info"`
	Host        string                 `json:"host,omitempty"`
	BasePath    string                 `json:"basePath,omitempty"`
	Schemes     []string               `json:"schemes,omitempty"`
	Paths       map[string]interface{} `json:"paths"`
	Definitions map[string]interface{} `json:"definitions,omitempty"`
	Components  map[string]interface{} `json:"components,omitempty"`
}

// NewCentralSwaggerServer creates a new central swagger server instance
func NewCentralSwaggerServer() *CentralSwaggerServer {
	server := &CentralSwaggerServer{
		microservices: make(map[string]*Microservice),
		router:        gin.Default(),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	server.setupRoutes()
	return server
}

// AddMicroservice adds a new microservice to be monitored
func (s *CentralSwaggerServer) AddMicroservice(name, baseURL, swaggerPath string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.microservices[name] = &Microservice{
		Name:        name,
		BaseURL:     baseURL,
		SwaggerPath: swaggerPath,
		Health:      false,
	}
}

// RemoveMicroservice removes a microservice from monitoring
func (s *CentralSwaggerServer) RemoveMicroservice(name string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.microservices, name)
}

// setupRoutes configures the HTTP routes
func (s *CentralSwaggerServer) setupRoutes() {
	// Health check endpoint
	s.router.GET("/health", s.healthCheck)

	// Microservices list endpoint
	s.router.GET("/api/microservices", s.getMicroservices)

	// Combined swagger spec endpoint
	s.router.GET("/api/swagger/combined.json", s.getCombinedSwagger)

	// Individual microservice swagger endpoint
	s.router.GET("/api/swagger/:service", s.getServiceSwagger)

	// Swagger UI endpoint with combined spec
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL("/api/swagger/combined.json")))

	// Root redirect to swagger UI
	s.router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	// Static files for custom UI
	s.router.Static("/static", "./static")

	// Custom microservices selector UI
	s.router.GET("/ui", s.customUI)
}

// healthCheck returns the health status of all microservices
func (s *CentralSwaggerServer) healthCheck(c *gin.Context) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	status := make(map[string]interface{})
	status["central_swagger"] = "healthy"
	status["microservices"] = s.microservices

	c.JSON(http.StatusOK, status)
}

// getMicroservices returns the list of registered microservices
func (s *CentralSwaggerServer) getMicroservices(c *gin.Context) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	services := make([]*Microservice, 0, len(s.microservices))
	for _, service := range s.microservices {
		services = append(services, service)
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"microservices": services,
		"count":         len(services),
	})
}

// getCombinedSwagger returns a combined swagger specification
func (s *CentralSwaggerServer) getCombinedSwagger(c *gin.Context) {
	combined := &SwaggerSpec{
		OpenAPI: "3.0.0",
		Info: map[string]interface{}{
			"title":       "Central Microservices API",
			"description": "Combined API documentation for all microservices",
			"version":     "1.0.0",
		},
		Paths:       make(map[string]interface{}),
		Components:  make(map[string]interface{}),
		Definitions: make(map[string]interface{}),
	}

	s.mutex.RLock()
	services := make([]*Microservice, 0, len(s.microservices))
	for _, service := range s.microservices {
		services = append(services, service)
	}
	s.mutex.RUnlock()

	// Fetch and merge swagger specs from all microservices
	for _, service := range services {
		spec, err := s.fetchSwaggerSpec(service)
		if err != nil {
			fmt.Printf("Failed to fetch swagger spec for %s: %v\n", service.Name, err)
			continue
		}

		s.mergeSwaggerSpec(combined, spec, service.Name)
	}

	c.JSON(http.StatusOK, combined)
}

// getServiceSwagger returns swagger spec for a specific service
func (s *CentralSwaggerServer) getServiceSwagger(c *gin.Context) {
	serviceName := c.Param("service")

	s.mutex.RLock()
	service, exists := s.microservices[serviceName]
	s.mutex.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	spec, err := s.fetchSwaggerSpec(service)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, spec)
}

// fetchSwaggerSpec fetches swagger specification from a microservice
func (s *CentralSwaggerServer) fetchSwaggerSpec(service *Microservice) (*SwaggerSpec, error) {
	url := strings.TrimSuffix(service.BaseURL, "/") + service.SwaggerPath

	resp, err := s.httpClient.Get(url)
	if err != nil {
		service.Health = false
		return nil, fmt.Errorf("failed to fetch swagger spec from %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		service.Health = false
		return nil, fmt.Errorf("received status %d from %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		service.Health = false
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var spec SwaggerSpec
	if err := json.Unmarshal(body, &spec); err != nil {
		service.Health = false
		return nil, fmt.Errorf("failed to parse swagger spec: %w", err)
	}

	service.Health = true
	return &spec, nil
}

// mergeSwaggerSpec merges a service's swagger spec into the combined spec
func (s *CentralSwaggerServer) mergeSwaggerSpec(combined *SwaggerSpec, spec *SwaggerSpec, serviceName string) {
	// Merge paths with service prefix
	for path, pathItem := range spec.Paths {
		prefixedPath := fmt.Sprintf("/%s%s", serviceName, path)
		combined.Paths[prefixedPath] = pathItem
	}

	// Merge components/definitions with service prefix
	if spec.Components != nil {
		if combined.Components == nil {
			combined.Components = make(map[string]interface{})
		}
		for key, value := range spec.Components {
			combined.Components[fmt.Sprintf("%s_%s", serviceName, key)] = value
		}
	}

	if spec.Definitions != nil {
		if combined.Definitions == nil {
			combined.Definitions = make(map[string]interface{})
		}
		for key, value := range spec.Definitions {
			combined.Definitions[fmt.Sprintf("%s_%s", serviceName, key)] = value
		}
	}
}

// customUI serves a custom UI for microservice selection
func (s *CentralSwaggerServer) customUI(c *gin.Context) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Central Swagger UI</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .service-card { 
            border: 1px solid #ddd; 
            border-radius: 8px; 
            padding: 20px; 
            margin: 10px 0; 
            background: #f9f9f9; 
        }
        .service-name { font-size: 18px; font-weight: bold; color: #333; }
        .service-url { color: #666; margin: 5px 0; }
        .status { padding: 5px 10px; border-radius: 4px; color: white; }
        .healthy { background-color: #28a745; }
        .unhealthy { background-color: #dc3545; }
        .btn { 
            display: inline-block; 
            padding: 8px 16px; 
            background: #007bff; 
            color: white; 
            text-decoration: none; 
            border-radius: 4px; 
            margin-right: 10px; 
        }
        .btn:hover { background: #0056b3; }
    </style>
</head>
<body>
    <h1>Central Swagger UI</h1>
    <h2>Available Microservices</h2>
    <div>
        <a href="/swagger/index.html" class="btn">View Combined API</a>
        <a href="/api/microservices" class="btn">API Endpoints</a>
    </div>
    <div id="services"></div>

    <script>
        fetch('/api/microservices')
            .then(response => response.json())
            .then(data => {
                const container = document.getElementById('services');
                data.microservices.forEach(service => {
                    const card = document.createElement('div');
                    card.className = 'service-card';
                    card.innerHTML = ` + "`" + `
                        <div class="service-name">${service.name}</div>
                        <div class="service-url">${service.base_url}</div>
                        <div class="status ${service.health ? 'healthy' : 'unhealthy'}">
                            ${service.health ? 'Healthy' : 'Unhealthy'}
                        </div>
                        <div style="margin-top: 10px;">
                            <a href="/api/swagger/${service.name}" class="btn">View Swagger JSON</a>
                            <a href="/swagger/index.html?url=/api/swagger/${service.name}" class="btn">View Individual UI</a>
                        </div>
                    ` + "`" + `;
                    container.appendChild(card);
                });
            });
    </script>
</body>
</html>`

	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, html)
}

// Start starts the central swagger server
func (s *CentralSwaggerServer) Start(addr string) error {
	// Start health checking for microservices
	go s.startHealthChecking()

	return s.router.Run(addr)
}

// startHealthChecking periodically checks the health of microservices
func (s *CentralSwaggerServer) startHealthChecking() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.checkMicroservicesHealth()
		}
	}
}

// checkMicroservicesHealth checks the health of all registered microservices
func (s *CentralSwaggerServer) checkMicroservicesHealth() {
	s.mutex.RLock()
	services := make([]*Microservice, 0, len(s.microservices))
	for _, service := range s.microservices {
		services = append(services, service)
	}
	s.mutex.RUnlock()

	for _, service := range services {
		go func(svc *Microservice) {
			_, err := s.fetchSwaggerSpec(svc)
			if err != nil {
				fmt.Printf("Health check failed for %s: %v\n", svc.Name, err)
			}
		}(service)
	}
}
