#!/bin/bash

# Test script for Central Swagger System

echo "🧪 Running Central Swagger Test Suite"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    local status=$1
    local message=$2
    
    case $status in
        "PASS")
            echo -e "${GREEN}✅ PASS${NC} - $message"
            ;;
        "FAIL")
            echo -e "${RED}❌ FAIL${NC} - $message"
            ;;
        "INFO")
            echo -e "${YELLOW}ℹ️  INFO${NC} - $message"
            ;;
    esac
}

# Function to run unit tests
run_unit_tests() {
    print_status "INFO" "Running unit tests..."
    
    # Test main package
    if go test -v ./... > test_results.log 2>&1; then
        print_status "PASS" "Unit tests completed successfully"
    else
        print_status "FAIL" "Unit tests failed"
        echo "Check test_results.log for details"
        return 1
    fi
    
    # Test coverage
    print_status "INFO" "Generating test coverage report..."
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    print_status "PASS" "Coverage report generated: coverage.html"
    
    return 0
}

# Function to run integration tests
run_integration_tests() {
    print_status "INFO" "Running integration tests..."
    
    # Start services in background
    ./start.sh > /dev/null 2>&1
    sleep 10
    
    # Test central swagger health
    if curl -s -f http://localhost:8080/health > /dev/null; then
        print_status "PASS" "Central swagger service is healthy"
    else
        print_status "FAIL" "Central swagger service health check failed"
        ./stop.sh > /dev/null 2>&1
        return 1
    fi
    
    # Test microservices
    local services=("auth-go:8081" "email-go:8082" "profile-go:8083")
    local all_healthy=true
    
    for service_port in "${services[@]}"; do
        IFS=':' read -r service port <<< "$service_port"
        
        if curl -s -f "http://localhost:${port}/swagger/doc.json" > /dev/null; then
            print_status "PASS" "$service swagger endpoint is accessible"
        else
            print_status "FAIL" "$service swagger endpoint is not accessible"
            all_healthy=false
        fi
    done
    
    # Test combined swagger API
    if curl -s -f http://localhost:8080/api/swagger/combined.json > /dev/null; then
        print_status "PASS" "Combined swagger API is working"
    else
        print_status "FAIL" "Combined swagger API is not working"
        all_healthy=false
    fi
    
    # Test microservices list API
    local response=$(curl -s http://localhost:8080/api/microservices)
    if echo "$response" | grep -q '"count":3'; then
        print_status "PASS" "Microservices API returns correct count"
    else
        print_status "FAIL" "Microservices API count mismatch"
        all_healthy=false
    fi
    
    # Stop services
    ./stop.sh > /dev/null 2>&1
    
    if [ "$all_healthy" = true ]; then
        return 0
    else
        return 1
    fi
}

# Function to run load tests
run_load_tests() {
    print_status "INFO" "Running basic load tests..."
    
    # Start services
    ./start.sh > /dev/null 2>&1
    sleep 10
    
    # Simple load test using curl
    local success_count=0
    local total_requests=100
    
    for i in $(seq 1 $total_requests); do
        if curl -s -f http://localhost:8080/health > /dev/null; then
            success_count=$((success_count + 1))
        fi
    done
    
    local success_rate=$((success_count * 100 / total_requests))
    
    if [ $success_rate -ge 95 ]; then
        print_status "PASS" "Load test completed - Success rate: ${success_rate}%"
    else
        print_status "FAIL" "Load test failed - Success rate: ${success_rate}% (expected >= 95%)"
        ./stop.sh > /dev/null 2>&1
        return 1
    fi
    
    ./stop.sh > /dev/null 2>&1
    return 0
}

# Function to validate swagger specifications
validate_swagger() {
    print_status "INFO" "Validating Swagger specifications..."
    
    # Start services
    ./start.sh > /dev/null 2>&1
    sleep 10
    
    local valid=true
    local services=("auth-go:8081" "email-go:8082" "profile-go:8083")
    
    for service_port in "${services[@]}"; do
        IFS=':' read -r service port <<< "$service_port"
        
        local swagger_json=$(curl -s "http://localhost:${port}/swagger/doc.json")
        
        # Basic validation - check if it's valid JSON with required fields
        if echo "$swagger_json" | jq '.openapi, .info.title, .paths' > /dev/null 2>&1; then
            print_status "PASS" "$service swagger specification is valid"
        else
            print_status "FAIL" "$service swagger specification is invalid"
            valid=false
        fi
    done
    
    # Validate combined swagger
    local combined_swagger=$(curl -s "http://localhost:8080/api/swagger/combined.json")
    if echo "$combined_swagger" | jq '.openapi, .info.title, .paths' > /dev/null 2>&1; then
        print_status "PASS" "Combined swagger specification is valid"
    else
        print_status "FAIL" "Combined swagger specification is invalid"
        valid=false
    fi
    
    ./stop.sh > /dev/null 2>&1
    
    if [ "$valid" = true ]; then
        return 0
    else
        return 1
    fi
}

# Function to check dependencies
check_dependencies() {
    print_status "INFO" "Checking dependencies..."
    
    local missing_deps=false
    
    # Check Go
    if command -v go &> /dev/null; then
        print_status "PASS" "Go is installed ($(go version | cut -d' ' -f3))"
    else
        print_status "FAIL" "Go is not installed"
        missing_deps=true
    fi
    
    # Check jq (for JSON validation)
    if command -v jq &> /dev/null; then
        print_status "PASS" "jq is available"
    else
        print_status "FAIL" "jq is not installed (needed for JSON validation)"
        missing_deps=true
    fi
    
    # Check curl
    if command -v curl &> /dev/null; then
        print_status "PASS" "curl is available"
    else
        print_status "FAIL" "curl is not installed"
        missing_deps=true
    fi
    
    if [ "$missing_deps" = true ]; then
        return 1
    else
        return 0
    fi
}

# Function to clean up test artifacts
cleanup_tests() {
    print_status "INFO" "Cleaning up test artifacts..."
    rm -f test_results.log coverage.out coverage.html
    print_status "PASS" "Test artifacts cleaned up"
}

# Main test execution
main() {
    local test_type="${1:-all}"
    local exit_code=0
    
    case "$test_type" in
        "unit")
            check_dependencies || exit 1
            run_unit_tests || exit_code=1
            ;;
        "integration")
            check_dependencies || exit 1
            run_integration_tests || exit_code=1
            ;;
        "load")
            check_dependencies || exit 1
            run_load_tests || exit_code=1
            ;;
        "swagger")
            check_dependencies || exit 1
            validate_swagger || exit_code=1
            ;;
        "all")
            check_dependencies || exit 1
            run_unit_tests || exit_code=1
            run_integration_tests || exit_code=1
            validate_swagger || exit_code=1
            run_load_tests || exit_code=1
            ;;
        "clean")
            cleanup_tests
            ;;
        *)
            echo "Usage: $0 [unit|integration|load|swagger|all|clean]"
            echo ""
            echo "Test types:"
            echo "  unit        - Run unit tests"
            echo "  integration - Run integration tests"
            echo "  load        - Run basic load tests"
            echo "  swagger     - Validate swagger specifications"
            echo "  all         - Run all tests (default)"
            echo "  clean       - Clean up test artifacts"
            exit 1
            ;;
    esac
    
    if [ $exit_code -eq 0 ]; then
        echo ""
        print_status "PASS" "All tests completed successfully! 🎉"
    else
        echo ""
        print_status "FAIL" "Some tests failed. Check the output above for details."
    fi
    
    exit $exit_code
}

# Execute main function
main "$@"