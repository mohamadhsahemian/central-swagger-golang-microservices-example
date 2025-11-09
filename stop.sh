#!/bin/bash

# Central Swagger Microservices Stop Script

echo "🛑 Stopping Central Swagger Microservices System"

# Function to stop a service
stop_service() {
    local service_name=$1
    local pid_file="logs/${service_name}.pid"
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if ps -p $pid > /dev/null; then
            echo "🔧 Stopping $service_name (PID: $pid)..."
            kill $pid
            
            # Wait for process to stop
            local count=0
            while ps -p $pid > /dev/null && [ $count -lt 10 ]; do
                sleep 1
                count=$((count + 1))
            done
            
            if ps -p $pid > /dev/null; then
                echo "⚠️  Force killing $service_name..."
                kill -9 $pid
            fi
            
            echo "✅ $service_name stopped"
        else
            echo "⚠️  $service_name was not running"
        fi
        rm -f "$pid_file"
    else
        echo "⚠️  No PID file found for $service_name"
    fi
}

# Stop all services
echo "🔧 Stopping all microservices..."

stop_service "central-swagger"
stop_service "auth-go"
stop_service "email-go"
stop_service "profile-go"

# Clean up any remaining processes on our ports
echo "🧹 Cleaning up any remaining processes..."

for port in 8080 8081 8082 8083; do
    local pid=$(lsof -ti:$port)
    if [ ! -z "$pid" ]; then
        echo "🔧 Killing process on port $port (PID: $pid)..."
        kill -9 $pid 2>/dev/null
    fi
done

echo ""
echo "✅ All services stopped successfully!"
echo "📄 Logs are preserved in the 'logs' directory"