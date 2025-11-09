#!/bin/bash

# Development script for Central Swagger System

echo "🔧 Central Swagger Development Tools"
echo ""

# Function to show usage
show_usage() {
    echo "Usage: $0 [command]"
    echo ""
    echo "Commands:"
    echo "  start         Start all services"
    echo "  stop          Stop all services"
    echo "  restart       Restart all services"
    echo "  status        Show status of all services"
    echo "  logs          Show logs for all services"
    echo "  test          Run tests"
    echo "  clean         Clean up logs and temporary files"
    echo "  install       Install dependencies for all services"
    echo "  add-service   Add a new microservice (interactive)"
    echo "  health        Check health of all services"
    echo ""
}

# Function to show service status
show_status() {
    echo "📊 Service Status:"
    echo ""
    
    local services=("central-swagger:8080" "auth-go:8081" "email-go:8082" "profile-go:8083")
    
    for service_port in "${services[@]}"; do
        IFS=':' read -r service port <<< "$service_port"
        local pid_file="logs/${service}.pid"
        
        if [ -f "$pid_file" ]; then
            local pid=$(cat "$pid_file")
            if ps -p $pid > /dev/null; then
                echo "✅ $service (Port $port, PID: $pid) - RUNNING"
            else
                echo "❌ $service (Port $port) - STOPPED (stale PID file)"
            fi
        else
            echo "⚪ $service (Port $port) - NOT STARTED"
        fi
    done
    
    echo ""
}

# Function to show logs
show_logs() {
    echo "📄 Recent logs:"
    echo ""
    
    if [ -d "logs" ]; then
        for log_file in logs/*.log; do
            if [ -f "$log_file" ]; then
                echo "=== $(basename "$log_file") ==="
                tail -n 10 "$log_file"
                echo ""
            fi
        done
    else
        echo "No logs directory found"
    fi
}

# Function to run tests
run_tests() {
    echo "🧪 Running tests..."
    
    # Test central swagger package
    echo "Testing central swagger package..."
    go test ./swagger/... -v
    
    # Test configuration package
    echo "Testing configuration package..."
    go test ./config/... -v
    
    # Test microservices
    for service in auth-go email-go profile-go; do
        echo "Testing $service..."
        (cd "microservices/$service" && go test -v)
    done
}

# Function to clean up
clean_up() {
    echo "🧹 Cleaning up..."
    
    # Remove logs
    rm -rf logs/
    echo "✅ Removed logs directory"
    
    # Remove temporary files
    find . -name "*.tmp" -delete
    find . -name "*.pid" -delete
    echo "✅ Removed temporary files"
    
    # Clean Go modules cache (optional)
    read -p "Clean Go modules cache? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        go clean -modcache
        echo "✅ Cleaned Go modules cache"
    fi
}

# Function to install dependencies
install_deps() {
    echo "📦 Installing dependencies..."
    
    # Central swagger dependencies
    echo "Installing central swagger dependencies..."
    go mod tidy
    
    # Microservices dependencies
    for service in auth-go email-go profile-go; do
        echo "Installing $service dependencies..."
        (cd "microservices/$service" && go mod tidy)
    done
    
    echo "✅ All dependencies installed"
}

# Function to add a new microservice
add_service() {
    echo "🚀 Adding a new microservice"
    echo ""
    
    read -p "Service name: " service_name
    read -p "Port number: " port_number
    read -p "Description: " description
    
    # Create service directory
    local service_dir="microservices/$service_name"
    mkdir -p "$service_dir"
    
    # Create go.mod
    cat > "$service_dir/go.mod" <<EOF
module $service_name

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/swaggo/files v1.0.1
	github.com/swaggo/gin-swagger v1.6.0
)
EOF

    # Create main.go template
    cat > "$service_dir/main.go" <<EOF
package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
)

// @title $service_name API
// @version 1.0
// @description $description
// @host localhost:$port_number
// @BasePath /api/v1

// @Summary Health check
// @Description Check if the service is healthy
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "$service_name"})
}

func main() {
	r := gin.Default()
	
	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", health)
	}
	
	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(files.Handler))
	
	// Mock swagger.json endpoint
	r.GET("/swagger/doc.json", func(c *gin.Context) {
		swagger := map[string]interface{}{
			"openapi": "3.0.0",
			"info": map[string]interface{}{
				"title":       "$service_name API",
				"description": "$description",
				"version":     "1.0.0",
			},
			"servers": []map[string]interface{}{
				{"url": "http://localhost:$port_number/api/v1"},
			},
			"paths": map[string]interface{}{
				"/health": map[string]interface{}{
					"get": map[string]interface{}{
						"tags":        []string{"health"},
						"summary":     "Health check",
						"description": "Check if the service is healthy",
						"responses": map[string]interface{}{
							"200": map[string]interface{}{
								"description": "Service is healthy",
								"content": map[string]interface{}{
									"application/json": map[string]interface{}{
										"schema": map[string]interface{}{
											"type": "object",
											"properties": map[string]interface{}{
												"status":  map[string]interface{}{"type": "string"},
												"service": map[string]interface{}{"type": "string"},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		}
		c.JSON(http.StatusOK, swagger)
	})
	
	r.Run(":$port_number")
}
EOF

    # Update configuration
    echo "📝 Adding service to configuration..."
    
    # Add to config.yaml
    cat >> config.yaml <<EOF
  - name: "$service_name"
    base_url: "http://localhost:$port_number"
    swagger_path: "/swagger/doc.json"
    enabled: true
EOF

    echo "✅ Service $service_name created successfully!"
    echo "📁 Location: $service_dir"
    echo "🔧 Run './dev.sh install' to install dependencies"
    echo "🚀 Add startup command to start.sh script"
}

# Function to check health
check_health() {
    echo "🏥 Health Check Results:"
    echo ""
    
    local services=("central-swagger:8080" "auth-go:8081" "email-go:8082" "profile-go:8083")
    
    for service_port in "${services[@]}"; do
        IFS=':' read -r service port <<< "$service_port"
        
        local health_url=""
        if [ "$service" = "central-swagger" ]; then
            health_url="http://localhost:$port/health"
        else
            health_url="http://localhost:$port/api/v1/health"
        fi
        
        local response=$(curl -s -w "%{http_code}" -o /dev/null "$health_url" 2>/dev/null)
        
        if [ "$response" = "200" ]; then
            echo "✅ $service - HEALTHY (HTTP $response)"
        else
            echo "❌ $service - UNHEALTHY (HTTP $response)"
        fi
    done
    
    echo ""
}

# Main script logic
case "${1:-help}" in
    start)
        ./start.sh
        ;;
    stop)
        ./stop.sh
        ;;
    restart)
        ./stop.sh
        sleep 2
        ./start.sh
        ;;
    status)
        show_status
        ;;
    logs)
        show_logs
        ;;
    test)
        run_tests
        ;;
    clean)
        clean_up
        ;;
    install)
        install_deps
        ;;
    add-service)
        add_service
        ;;
    health)
        check_health
        ;;
    help|--help|-h)
        show_usage
        ;;
    *)
        echo "❌ Unknown command: $1"
        echo ""
        show_usage
        exit 1
        ;;
esac