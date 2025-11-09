#!/bin/bash

# Pre-push verification script
echo "🔍 Running pre-push verification..."

# Check if all required files exist
required_files=(
    "main.go"
    "go.mod"
    "config.yaml"
    "config.json"
    "README.md"
    "LICENSE"
    "CONTRIBUTING.md"
    ".gitignore"
    "Dockerfile"
    "docker-compose.yml"
)

echo "📁 Checking required files..."
for file in "${required_files[@]}"; do
    if [ -f "$file" ]; then
        echo "✅ $file"
    else
        echo "❌ $file - MISSING"
        exit 1
    fi
done

# Check Go modules
echo "🔧 Checking Go modules..."
if go mod verify; then
    echo "✅ Go modules verified"
else
    echo "❌ Go module verification failed"
    exit 1
fi

# Check syntax
echo "🔍 Checking Go syntax..."
if go vet ./...; then
    echo "✅ Go syntax check passed"
else
    echo "❌ Go syntax check failed"
    exit 1
fi

# Check if microservices exist
microservices=("auth-go" "email-go" "profile-go")
echo "🔍 Checking microservices..."
for service in "${microservices[@]}"; do
    if [ -d "microservices/$service" ]; then
        echo "✅ microservices/$service"
    else
        echo "❌ microservices/$service - MISSING"
        exit 1
    fi
done

# Check JSON configuration validity
echo "🔍 Checking JSON configuration..."
if python3 -m json.tool config.json > /dev/null 2>&1; then
    echo "✅ config.json is valid"
else
    echo "❌ config.json is invalid JSON"
    exit 1
fi

# Check YAML configuration validity
echo "🔍 Checking YAML configuration..."
if python3 -c "import yaml; yaml.safe_load(open('config.yaml'))" 2>/dev/null; then
    echo "✅ config.yaml is valid"
else
    echo "❌ config.yaml is invalid YAML"
    exit 1
fi

echo ""
echo "🎉 All pre-push checks passed!"
echo "✨ Ready to push to GitHub!"
echo ""
