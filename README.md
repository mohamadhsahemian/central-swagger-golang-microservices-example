# 🌟 Central Swagger UI for Microservices

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker)](Dockerfile)
[![Swagger](https://img.shields.io/badge/Swagger-3.0-85EA2D?style=for-the-badge&logo=swagger)](https://swagger.io/)

**A powerful, centralized Swagger UI solution for managing and documenting multiple microservices in Go.**

> 🔗 **Live Demo**: [GitHub Repository](https://github.com/mohamadhsahemian/central-swagger-golang-microservices-example)

![Central Swagger Architecture](https://img.shields.io/badge/Microservices-Architecture-blue?style=flat-square)

## 🚀 Quick Start from GitHub

```bash
# Clone the repository
git clone https://github.com/mohamadhsahemian/central-swagger-golang-microservices-example.git
cd central-swagger-golang-microservices-example

# Make scripts executable
chmod +x *.sh

# Start all services
./start.sh

# Access Central Swagger UI
open http://localhost:8080
```

## ✨ Features

- **Centralized Documentation**: All microservice APIs in one place
- **Dynamic Discovery**: Automatically detects and integrates microservices
- **Health Monitoring**: Real-time health status of all services
- **Combined API View**: Unified Swagger specification for all services
- **Individual Service Views**: Browse each microservice separately
- **Custom UI**: Enhanced interface for service management
- **Configuration Management**: JSON/YAML configuration support

## Quick Start

### 1. Start the Central Swagger Server

```bash
cd /home/mohamad/project/central-swager
go mod tidy
go run main.go
```

The central swagger UI will be available at: http://localhost:8080

### 2. Start Sample Microservices

```bash
# Terminal 1 - Auth Service
cd microservices/auth-go
go mod tidy
go run main.go

# Terminal 2 - Email Service
cd microservices/email-go
go mod tidy
go run main.go

# Terminal 3 - Profile Service
cd microservices/profile-go
go mod tidy
go run main.go
```

## Available URLs

- **Central Swagger UI**: http://localhost:8080
- **Custom UI**: http://localhost:8080/ui
- **Combined API**: http://localhost:8080/swagger/index.html
- **API Endpoints**: http://localhost:8080/api/microservices
- **Health Check**: http://localhost:8080/health

### Individual Microservices

- **Auth Service**: http://localhost:8081/swagger/index.html
- **Email Service**: http://localhost:8082/swagger/index.html
- **Profile Service**: http://localhost:8083/swagger/index.html

## Configuration

### Using YAML (config.yaml)
```yaml
microservices:
  - name: "auth-go"
    base_url: "http://localhost:8081"
    swagger_path: "/swagger/doc.json"
    enabled: true
  - name: "email-go"
    base_url: "http://localhost:8082"
    swagger_path: "/swagger/doc.json"
    enabled: true

server:
  port: "8080"
  host: "0.0.0.0"
```

### Using JSON (config.json)
```json
{
  "microservices": [
    {
      "name": "auth-go",
      "base_url": "http://localhost:8081",
      "swagger_path": "/swagger/doc.json",
      "enabled": true
    }
  ],
  "server": {
    "port": "8080",
    "host": "0.0.0.0"
  }
}
```

## Adding New Microservices

### Programmatically
```go
server := swagger.NewCentralSwaggerServer()
server.AddMicroservice("new-service", "http://localhost:8084", "/swagger/doc.json")
```

### Configuration File
Add to your config.yaml or config.json:
```yaml
- name: "new-service"
  base_url: "http://localhost:8084"
  swagger_path: "/swagger/doc.json"
  enabled: true
```

## API Endpoints

### Central Swagger Endpoints

- `GET /` - Redirect to Swagger UI
- `GET /swagger/*any` - Swagger UI with combined spec
- `GET /ui` - Custom microservices management UI
- `GET /health` - Health status of all services
- `GET /api/microservices` - List of registered microservices
- `GET /api/swagger/combined.json` - Combined Swagger specification
- `GET /api/swagger/:service` - Individual service Swagger spec

## Architecture

```
┌─────────────────────┐    ┌─────────────────────┐
│   Central Swagger   │    │   Microservice 1    │
│      Server         │────│    (auth-go)        │
│    (Port 8080)      │    │    (Port 8081)      │
└─────────────────────┘    └─────────────────────┘
           │                ┌─────────────────────┐
           │                │   Microservice 2    │
           └────────────────│   (email-go)        │
           │                │    (Port 8082)      │
           │                └─────────────────────┘
           │                ┌─────────────────────┐
           │                │   Microservice 3    │
           └────────────────│  (profile-go)       │
                            │    (Port 8083)      │
                            └─────────────────────┘
```

## Package Structure

```
central-swager/
├── main.go                 # Main application entry point
├── go.mod                  # Go module definition
├── config.yaml             # YAML configuration
├── config.json             # JSON configuration
├── swagger/                # Core swagger package
│   └── central.go          # Central swagger server implementation
├── config/                 # Configuration management
│   └── config.go           # Configuration loader
└── microservices/          # Sample microservices
    ├── auth-go/
    │   ├── main.go
    │   └── go.mod
    ├── email-go/
    │   ├── main.go
    │   └── go.mod
    └── profile-go/
        ├── main.go
        └── go.mod
```

## Features in Detail

### 1. Health Monitoring
The system continuously monitors the health of all registered microservices and updates their status in real-time.

### 2. Dynamic Service Discovery
Services can be added or removed without restarting the central server.

### 3. Combined API Documentation
All microservice APIs are combined into a single Swagger specification with proper namespacing.

### 4. Individual Service Access
Each microservice can be accessed individually through the central UI.

### 5. Custom Management Interface
A custom HTML interface provides an overview of all services with their health status.

## Dependencies

```go
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/swaggo/files v1.0.1
    github.com/swaggo/gin-swagger v1.6.0
    github.com/swaggo/swag v1.16.1
    gopkg.in/yaml.v2 v2.4.0
)
```

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o central-swagger main.go
./central-swagger
```

### Docker Support
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o central-swagger main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/central-swagger .
COPY --from=builder /app/config.yaml .
EXPOSE 8080
CMD ["./central-swagger"]
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add your microservice or enhancement
4. Update configuration files
5. Test your changes
6. Submit a pull request

## License

This project is licensed under the MIT License.