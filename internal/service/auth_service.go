package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/mmcomp/dekamond/internal/config"
	"github.com/mmcomp/dekamond/internal/models"
	"github.com/mmcomp/dekamond/internal/storage"
)

type AuthService struct {
	userStorage storage.UserStorage
	otpStorage  storage.OTPStorage
	config      *config.Config
}

func NewAuthService(userStorage storage.UserStorage, otpStorage storage.OTPStorage, cfg *config.Config) *AuthService {
	return &AuthService{
		userStorage: userStorage,
		otpStorage:  otpStorage,
		config:      cfg,
	}
}

func (s *AuthService) RequestOTP(ctx context.Context, phoneNumber string) error {
	// Check rate limiting first
	count, err := s.otpStorage.GetRequestCount(ctx, phoneNumber)
	if err != nil {
		return fmt.Errorf("failed to check rate limit: %w", err)
	}

	if count >= s.config.RateLimitMax {
		return errors.New("rate limit exceeded. Please try again later")
	}

	// Generate OTP
	otp := storage.GenerateOTP()

	// Store OTP
	err = s.otpStorage.Store(ctx, phoneNumber, otp, s.config.OTPExpiry)
	if err != nil {
		return fmt.Errorf("failed to store OTP: %w", err)
	}

	// Increment request count after successful OTP storage
	err = s.otpStorage.IncrementRequestCount(ctx, phoneNumber)
	if err != nil {
		log.Printf("Warning: failed to increment request count: %v", err)
	}

	// Print OTP to console (for development)
	log.Printf("OTP for %s: %s (expires in %d minutes)", phoneNumber, otp, s.config.OTPExpiry)

	return nil
}

func (s *AuthService) VerifyOTP(ctx context.Context, phoneNumber, otp string) (*models.VerifyOTPResponse, error) {
	// Verify OTP
	valid, err := s.otpStorage.Get(ctx, phoneNumber, otp)
	if err != nil {
		return nil, fmt.Errorf("OTP verification failed: %w", err)
	}

	if !valid {
		return nil, errors.New("invalid OTP")
	}

	// Check if user exists
	user, err := s.userStorage.GetByPhoneNumber(ctx, phoneNumber)
	isNewUser := false

	if err != nil {
		// User doesn't exist, create new user
		user = &models.User{
			ID:           uuid.New().String(),
			PhoneNumber:  phoneNumber,
			RegisteredAt: time.Now(),
		}

		err = s.userStorage.Create(ctx, user)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
		isNewUser = true
	}

	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now
	err = s.userStorage.Update(ctx, user)
	if err != nil {
		log.Printf("Warning: failed to update last login time: %v", err)
	}

	// Generate JWT token
	token, err := s.generateJWT(user.ID, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Delete OTP after successful verification
	err = s.otpStorage.Delete(ctx, phoneNumber)
	if err != nil {
		log.Printf("Warning: failed to delete OTP: %v", err)
	}

	userResponse := models.UserResponse{
		ID:            user.ID,
		PhoneNumber:   user.PhoneNumber,
		RegisteredAt:  user.RegisteredAt,
		LastLoginAt:   user.LastLoginAt,
	}

	message := "Login successful"
	if isNewUser {
		message = "Registration and login successful"
	}

	return &models.VerifyOTPResponse{
		Message:   message,
		Token:     token,
		User:      userResponse,
		IsNewUser: isNewUser,
	}, nil
}

func (s *AuthService) generateJWT(userID, phoneNumber string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expires in 24 hours
		Issuer:    "dekamond-auth-service",
		Audience:  []string{"dekamond-users"},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
