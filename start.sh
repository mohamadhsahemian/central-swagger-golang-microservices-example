#!/bin/bash

# Central Swagger Microservices Startup Script

echo "🚀 Starting Central Swagger Microservices System"

# Function to check if a port is available
check_port() {
    if lsof -Pi :$1 -sTCP:LISTEN -t >/dev/null ; then
        echo "❌ Port $1 is already in use"
        return 1
    else
        echo "✅ Port $1 is available"
        return 0
    fi
}

# Function to start a service in the background
start_service() {
    local service_name=$1
    local service_path=$2
    local port=$3
    
    echo "🔧 Starting $service_name on port $port..."
    cd "$service_path"
    
    # Install dependencies
    echo "📦 Installing dependencies for $service_name..."
    go mod tidy
    
    # Start the service
    nohup go run main.go > "../logs/${service_name}.log" 2>&1 &
    echo $! > "../logs/${service_name}.pid"
    
    # Wait a moment for service to start
    sleep 3
    
    # Check if service is running
    if ps -p $(cat "../logs/${service_name}.pid") > /dev/null; then
        echo "✅ $service_name started successfully (PID: $(cat "../logs/${service_name}.pid"))"
    else
        echo "❌ Failed to start $service_name"
    fi
    
    cd - > /dev/null
}

# Create logs directory
mkdir -p logs

# Check required ports
echo "🔍 Checking port availability..."
check_port 8080 || exit 1
check_port 8081 || exit 1
check_port 8082 || exit 1
check_port 8083 || exit 1

# Start microservices
echo "🚀 Starting microservices..."

start_service "auth-go" "microservices/auth-go" 8081
start_service "email-go" "microservices/email-go" 8082
start_service "profile-go" "microservices/profile-go" 8083

# Start central swagger server
echo "🔧 Starting Central Swagger Server on port 8080..."
go mod tidy
nohup go run main.go > "logs/central-swagger.log" 2>&1 &
echo $! > "logs/central-swagger.pid"

# Wait a moment for central server to start
sleep 5

# Check if central server is running
if ps -p $(cat "logs/central-swagger.pid") > /dev/null; then
    echo "✅ Central Swagger Server started successfully (PID: $(cat "logs/central-swagger.pid"))"
else
    echo "❌ Failed to start Central Swagger Server"
    exit 1
fi

echo ""
echo "🎉 All services started successfully!"
echo ""
echo "📋 Service URLs:"
echo "   🌐 Central Swagger UI:    http://localhost:8080"
echo "   🎛️  Custom Management UI:  http://localhost:8080/ui"
echo "   📊 Health Check:          http://localhost:8080/health"
echo "   🔐 Auth Service:          http://localhost:8081/swagger/index.html"
echo "   📧 Email Service:         http://localhost:8082/swagger/index.html"
echo "   👤 Profile Service:       http://localhost:8083/swagger/index.html"
echo ""
echo "📄 Logs are stored in the 'logs' directory"
echo "🛑 Run './stop.sh' to stop all services"