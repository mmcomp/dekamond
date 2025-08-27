package config

import (
	"os"
	"strconv"
)

type Config struct {
	JWTSecret       string
	OTPExpiry       int // in minutes
	RateLimitMax    int
	RateLimitWindow int // in minutes
}

func Load() *Config {
	otpExpiry := 2 // default 2 minutes
	if val := os.Getenv("OTP_EXPIRY_MINUTES"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			otpExpiry = parsed
		}
	}

	rateLimitMax := 3 // default 3 requests
	if val := os.Getenv("RATE_LIMIT_MAX"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			rateLimitMax = parsed
		}
	}

	rateLimitWindow := 10 // default 10 minutes
	if val := os.Getenv("RATE_LIMIT_WINDOW_MINUTES"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			rateLimitWindow = parsed
		}
	}

	return &Config{
		JWTSecret:       getEnvOrDefault("JWT_SECRET", "your-secret-key-change-in-production"),
		OTPExpiry:       otpExpiry,
		RateLimitMax:    rateLimitMax,
		RateLimitWindow: rateLimitWindow,
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
