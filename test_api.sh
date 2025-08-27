#!/bin/bash

# Test script for Dekamond OTP Authentication Service

echo "🚀 Testing Dekamond OTP Authentication Service"
echo "=============================================="

# Base URL
BASE_URL="http://localhost:8080"

# Test health endpoint
echo -e "\n1. Testing health endpoint..."
curl -s "$BASE_URL/health" | jq '.' 2>/dev/null || curl -s "$BASE_URL/health"

# Test OTP request
echo -e "\n\n2. Requesting OTP for phone number +1234567890..."
OTP_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/request-otp" \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+1234567890"}')

echo "OTP Response: $OTP_RESPONSE"

# Note: In a real scenario, you would receive the OTP via SMS
# For this demo, check the console logs for the generated OTP
echo -e "\n📱 Check the console logs above for the generated OTP"
echo "   The OTP is printed to the console for development purposes"

# Wait for user input to continue
echo -e "\n⏳ Press Enter when you have the OTP from the console logs..."
read -r

# Get OTP from user
echo -e "\n3. Enter the OTP from the console logs:"
read -r OTP

# Test OTP verification
echo -e "\n4. Verifying OTP..."
VERIFY_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/verify-otp" \
  -H "Content-Type: application/json" \
  -d "{\"phone_number\": \"+1234567890\", \"otp\": \"$OTP\"}")

echo "Verification Response: $VERIFY_RESPONSE"

# Extract JWT token
TOKEN=$(echo "$VERIFY_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -n "$TOKEN" ]; then
    echo -e "\n✅ Authentication successful! JWT token: $TOKEN"
    
    # Test protected user endpoints
    echo -e "\n5. Testing protected user endpoints..."
    
    # Get users list
    echo -e "\n   Getting users list..."
    USERS_RESPONSE=$(curl -s -X GET "$BASE_URL/api/v1/users" \
      -H "Authorization: Bearer $TOKEN")
    echo "   Users Response: $USERS_RESPONSE"
    
    # Get specific user (we'll need the user ID from the verification response)
    USER_ID=$(echo "$VERIFY_RESPONSE" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
    if [ -n "$USER_ID" ]; then
        echo -e "\n   Getting user details for ID: $USER_ID..."
        USER_RESPONSE=$(curl -s -X GET "$BASE_URL/api/v1/users/$USER_ID" \
          -H "Authorization: Bearer $TOKEN")
        echo "   User Details: $USER_RESPONSE"
    fi
    
else
    echo -e "\n❌ Authentication failed. Please check the OTP and try again."
fi

echo -e "\n\n🏁 API testing completed!"
echo "   Check the Swagger documentation at: $BASE_URL/swagger/index.html"
