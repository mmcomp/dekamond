package service

import (
	"context"
	"testing"

	"github.com/mmcomp/dekamond/internal/config"
	"github.com/mmcomp/dekamond/internal/storage"
)

func TestAuthService_RequestOTP(t *testing.T) {
	// Create test dependencies
	userStorage := storage.NewInMemoryUserStorage()
	otpStorage := storage.NewInMemoryOTPStorage()
	cfg := &config.Config{
		JWTSecret:       "test-secret",
		OTPExpiry:       2,
		RateLimitMax:    3,
		RateLimitWindow: 10,
	}

	authService := NewAuthService(userStorage, otpStorage, cfg)

	// Test successful OTP request
	err := authService.RequestOTP(context.Background(), "+1234567890")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test rate limiting - should allow 3 requests
	for i := 0; i < 2; i++ { // Already made 1 request above, so 2 more
		err := authService.RequestOTP(context.Background(), "+1234567890")
		if err != nil {
			t.Errorf("Expected no error on request %d, got %v", i+2, err)
		}
	}

	// Test rate limit exceeded - 4th request should fail
	err = authService.RequestOTP(context.Background(), "+1234567890")
	if err == nil || err.Error() != "rate limit exceeded. Please try again later" {
		t.Errorf("Expected rate limit error, got %v", err)
	}
}

func TestAuthService_VerifyOTP(t *testing.T) {
	// Create test dependencies
	userStorage := storage.NewInMemoryUserStorage()
	otpStorage := storage.NewInMemoryOTPStorage()
	cfg := &config.Config{
		JWTSecret:      "test-secret",
		OTPExpiry:      2,
		RateLimitMax:   3,
		RateLimitWindow: 10,
	}

	authService := NewAuthService(userStorage, otpStorage, cfg)

	// Request OTP first
	phoneNumber := "+1234567890"
	err := authService.RequestOTP(context.Background(), phoneNumber)
	if err != nil {
		t.Fatalf("Failed to request OTP: %v", err)
	}

	// Get the actual stored OTP for testing
	storedOTP, err := otpStorage.GetStoredOTP(context.Background(), phoneNumber)
	if err != nil {
		t.Fatalf("Failed to get stored OTP: %v", err)
	}

	// Test OTP verification with incorrect OTP first
	_, err = authService.VerifyOTP(context.Background(), phoneNumber, "000000")
	if err == nil || err.Error() != "OTP verification failed: invalid OTP" {
		t.Errorf("Expected invalid OTP error, got %v", err)
	}

	// Test OTP verification with correct OTP
	response, err := authService.VerifyOTP(context.Background(), phoneNumber, storedOTP)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Error("Expected response, got nil")
	}

	if response.User.PhoneNumber != phoneNumber {
		t.Errorf("Expected phone number %s, got %s", phoneNumber, response.User.PhoneNumber)
	}
}
