#!/bin/bash

# Git Setup Script for Central Swagger Microservices Project
# Repository: https://github.com/mohamadhsahemian/central-swagger-golang-microservices-example.git

set -e  # Exit on any error

echo "🚀 Setting up Git repository for Central Swagger Microservices..."

# Repository URL
REPO_URL="https://github.com/mohamadhsahemian/central-swagger-golang-microservices-example.git"

# Navigate to project directory
cd /home/mohamad/project/central-swager

# Initialize git repository
echo "📁 Initializing Git repository..."
git init

# Add all files to staging
echo "📝 Adding all files to Git..."
git add .

# Create initial commit
echo "💾 Creating initial commit..."
git commit -m "🎉 Initial commit: Central Swagger UI for Microservices

✨ Features:
- Centralized Swagger UI for multiple microservices
- Dynamic service discovery and registration
- Health monitoring for all services  
- Combined API documentation
- Individual service access
- Configuration management (JSON/YAML)
- Sample microservices: auth-go, email-go, profile-go

🛠️ Technologies:
- Go with Gin framework
- Swagger/OpenAPI 3.0
- Docker support
- RESTful APIs

📚 Documentation:
- Complete setup and usage guide
- API endpoint documentation
- Configuration examples
- Docker deployment ready"

# Add remote repository
echo "🔗 Adding remote repository..."
git remote add origin $REPO_URL

# Set main branch
echo "🌿 Setting up main branch..."
git branch -M main

# Push to GitHub
echo "⬆️ Pushing to GitHub..."
echo "⚠️ You may be prompted for your GitHub credentials"
git push -u origin main

echo ""
echo "✅ Successfully pushed to GitHub!"
echo "🌐 Repository URL: $REPO_URL"
echo ""
echo "📖 Next steps:"
echo "   1. Visit your repository on GitHub"
echo "   2. Add a description and topics"
echo "   3. Set up GitHub Pages (optional)"
echo "   4. Configure branch protection rules"
echo ""
echo "🚀 To start the application:"
echo "   chmod +x start.sh"
echo "   ./start.sh"
echo ""
