package swagger
package swagger

import (
	"testing"
	"net/http"
	"net/http/httptest"
	"encoding/json"
)

func TestNewCentralSwaggerServer(t *testing.T) {
	server := NewCentralSwaggerServer()
	if server == nil {
		t.Fatal("Expected server to be created, got nil")
	}
	
	if len(server.microservices) != 0 {
		t.Errorf("Expected 0 microservices, got %d", len(server.microservices))
	}
}

func TestAddMicroservice(t *testing.T) {
	server := NewCentralSwaggerServer()
	
	server.AddMicroservice("test-service", "http://localhost:8080", "/swagger/doc.json")
	
	if len(server.microservices) != 1 {
		t.Errorf("Expected 1 microservice, got %d", len(server.microservices))
	}
	
	service, exists := server.microservices["test-service"]
	if !exists {
		t.Fatal("Expected test-service to exist")
	}
	
	if service.Name != "test-service" {
		t.Errorf("Expected name 'test-service', got '%s'", service.Name)
	}
	
	if service.BaseURL != "http://localhost:8080" {
		t.Errorf("Expected base URL 'http://localhost:8080', got '%s'", service.BaseURL)
	}
}

func TestRemoveMicroservice(t *testing.T) {
	server := NewCentralSwaggerServer()
	
	server.AddMicroservice("test-service", "http://localhost:8080", "/swagger/doc.json")
	server.RemoveMicroservice("test-service")
	
	if len(server.microservices) != 0 {
		t.Errorf("Expected 0 microservices after removal, got %d", len(server.microservices))
	}
}

func TestHealthCheckEndpoint(t *testing.T) {
	server := NewCentralSwaggerServer()
	
	req, _ := http.NewRequest("GET", "/health", nil)
	rr := httptest.NewRecorder()
	
	server.router.ServeHTTP(rr, req)
	
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}
	
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}
	
	if response["central_swagger"] != "healthy" {
		t.Errorf("Expected central_swagger to be 'healthy', got %v", response["central_swagger"])
	}
}

func TestGetMicroservicesEndpoint(t *testing.T) {
	server := NewCentralSwaggerServer()
	server.AddMicroservice("test-service", "http://localhost:8080", "/swagger/doc.json")
	
	req, _ := http.NewRequest("GET", "/api/microservices", nil)
	rr := httptest.NewRecorder()
	
	server.router.ServeHTTP(rr, req)
	
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}
	
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}
	
	count, ok := response["count"].(float64)
	if !ok || count != 1 {
		t.Errorf("Expected count to be 1, got %v", response["count"])
	}
}