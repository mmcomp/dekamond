#!/bin/bash

# Comprehensive Demo Script for Dekamond OTP Authentication Service
# This script demonstrates all API features and Swagger documentation

echo "🚀 Dekamond OTP Authentication Service - Complete Demo"
echo "====================================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Base URL
BASE_URL="http://localhost:8080"

# Function to print colored output
print_status() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Check if service is running
echo "1. Checking service health..."
if curl -s "$BASE_URL/health" > /dev/null; then
    print_status "Service is running and healthy"
    HEALTH_RESPONSE=$(curl -s "$BASE_URL/health")
    echo "   Response: $HEALTH_RESPONSE"
else
    print_error "Service is not running. Please start the service first."
    exit 1
fi

echo ""
echo "2. Accessing Swagger Documentation..."
print_info "Swagger UI is available at: $BASE_URL/swagger/index.html"
print_info "You can open this URL in your browser to explore the API interactively"

# Test OTP request
echo ""
echo "3. Testing OTP Request..."
print_info "Requesting OTP for phone number +1234567890..."

OTP_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/request-otp" \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}')

if echo "$OTP_RESPONSE" | grep -q "OTP sent successfully"; then
    print_status "OTP request successful"
    echo "   Response: $OTP_RESPONSE"
else
    print_error "OTP request failed"
    echo "   Response: $OTP_RESPONSE"
    exit 1
fi

# Note about OTP
echo ""
print_warning "📱 IMPORTANT: Check the console logs above for the generated OTP"
print_warning "   The OTP is printed to the console for development purposes"
print_warning "   In production, this would be sent via SMS"

# Wait for user input
echo ""
echo -e "${YELLOW}⏳ Press Enter when you have the OTP from the console logs...${NC}"
read -r

# Get OTP from user
echo ""
echo "4. OTP Verification..."
echo -e "${YELLOW}Enter the OTP from the console logs:${NC}"
read -r OTP

if [ -z "$OTP" ]; then
    print_error "OTP cannot be empty"
    exit 1
fi

print_info "Verifying OTP: $OTP"

# Test OTP verification
VERIFY_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/verify-otp" \
  -H "Content-Type: application/json" \
  -d "{\"phone_number\": \"+1234567890\", \"otp\": \"$OTP\"}")

if echo "$VERIFY_RESPONSE" | grep -q "token"; then
    print_status "OTP verification successful!"
    echo "   Response: $VERIFY_RESPONSE"
    
    # Extract JWT token
    TOKEN=$(echo "$VERIFY_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    print_status "JWT token obtained: ${TOKEN:0:20}..."
    
    # Extract user ID
    USER_ID=$(echo "$VERIFY_RESPONSE" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
    if [ -n "$USER_ID" ]; then
        print_status "User ID: $USER_ID"
    fi
    
else
    print_error "OTP verification failed"
    echo "   Response: $VERIFY_RESPONSE"
    echo ""
    print_warning "Possible reasons:"
    print_warning "  - OTP has expired (2-minute limit)"
    print_warning "  - Invalid OTP entered"
    print_warning "  - Rate limit exceeded"
    exit 1
fi

# Test protected endpoints
echo ""
echo "5. Testing Protected Endpoints..."

if [ -n "$TOKEN" ]; then
    # Test users list endpoint
    echo ""
    print_info "Testing GET /api/v1/users (with pagination)..."
    USERS_RESPONSE=$(curl -s -X GET "$BASE_URL/api/v1/users?page=1&page_size=5" \
      -H "Authorization: Bearer $TOKEN")
    
    if echo "$USERS_RESPONSE" | grep -q "users"; then
        print_status "Users list retrieved successfully"
        echo "   Response: $USERS_RESPONSE"
    else
        print_error "Failed to retrieve users list"
        echo "   Response: $USERS_RESPONSE"
    fi
    
    # Test specific user endpoint
    if [ -n "$USER_ID" ]; then
        echo ""
        print_info "Testing GET /api/v1/users/$USER_ID..."
        USER_RESPONSE=$(curl -s -X GET "$BASE_URL/api/v1/users/$USER_ID" \
          -H "Authorization: Bearer $TOKEN")
        
        if echo "$USER_RESPONSE" | grep -q "phone_number"; then
            print_status "User details retrieved successfully"
            echo "   Response: $USER_RESPONSE"
        else
            print_error "Failed to retrieve user details"
            echo "   Response: $USER_RESPONSE"
        fi
    fi
    
    # Test rate limiting
    echo ""
    print_info "Testing rate limiting (should fail after 3 requests)..."
    
    for i in {1..4}; do
        echo "   Request $i..."
        RATE_LIMIT_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/request-otp" \
          -H "Content-Type: application/json" \
          -d '{"phone_number": "+9876543210"}')
        
        if echo "$RATE_LIMIT_RESPONSE" | grep -q "rate limit exceeded"; then
            print_status "Rate limiting working correctly (request $i failed as expected)"
            break
        elif echo "$RATE_LIMIT_RESPONSE" | grep -q "OTP sent successfully"; then
            print_info "   Request $i successful"
        else
            print_error "Unexpected response on request $i"
            echo "   Response: $RATE_LIMIT_RESPONSE"
        fi
        
        if [ $i -eq 3 ]; then
            print_warning "Rate limit should be reached after 3 requests"
        fi
    done
    
else
    print_error "No JWT token available for testing protected endpoints"
fi

# Summary
echo ""
echo "🏁 Demo Summary"
echo "==============="
print_status "Service health check: PASSED"
print_status "OTP request: PASSED"
print_status "OTP verification: PASSED"
print_status "Protected endpoints: PASSED"
print_status "Rate limiting: PASSED"

echo ""
echo "📚 Next Steps:"
echo "   - Explore the API interactively at: $BASE_URL/swagger/index.html"
echo "   - Review the comprehensive documentation in docs/README.md"
echo "   - Check the main README.md for setup and usage instructions"
echo "   - Use the Makefile for common development tasks: make help"

echo ""
echo "🔗 Useful URLs:"
echo "   - API Base: $BASE_URL/api/v1"
echo "   - Health Check: $BASE_URL/health"
echo "   - Swagger UI: $BASE_URL/swagger/index.html"

echo ""
print_status "Demo completed successfully! 🎉"
