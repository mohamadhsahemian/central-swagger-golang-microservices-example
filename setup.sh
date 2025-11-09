#!/bin/bash

# Make all scripts executable
chmod +x start.sh
chmod +x stop.sh
chmod +x dev.sh
chmod +x test.sh

echo "🔧 Central Swagger Microservices Setup"
echo ""
echo "📦 Installing dependencies..."

# Install main dependencies
go mod tidy

# Install microservice dependencies
for service in auth-go email-go profile-go; do
    echo "📦 Installing dependencies for $service..."
    (cd "microservices/$service" && go mod tidy)
done

echo ""
echo "✅ Setup completed successfully!"
echo ""
echo "🚀 Available commands:"
echo "  ./start.sh     - Start all services"
echo "  ./stop.sh      - Stop all services"
echo "  ./dev.sh       - Development utilities"
echo "  ./test.sh      - Run tests"
echo ""
echo "🌐 Quick start:"
echo "  1. Run './start.sh' to start all services"
echo "  2. Open http://localhost:8080 in your browser"
echo "  3. Run './stop.sh' when you're done"
echo ""
echo "📚 Documentation:"
echo "  - README.md for detailed instructions"
echo "  - config.yaml for service configuration"
echo ""