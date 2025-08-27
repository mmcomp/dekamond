package storage

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type OTPData struct {
	OTP           string
	ExpiresAt     time.Time
}

type RequestData struct {
	RequestCount  int
	LastRequestAt time.Time
}

type InMemoryOTPStorage struct {
	otps     map[string]*OTPData
	requests map[string]*RequestData
	mutex    sync.RWMutex
}

func NewInMemoryOTPStorage() *InMemoryOTPStorage {
	storage := &InMemoryOTPStorage{
		otps:     make(map[string]*OTPData),
		requests: make(map[string]*RequestData),
	}
	
	// Start cleanup goroutine
	go storage.cleanupExpiredOTPs()
	
	return storage
}

func (s *InMemoryOTPStorage) Store(ctx context.Context, phoneNumber, otp string, expiryMinutes int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	expiresAt := time.Now().Add(time.Duration(expiryMinutes) * time.Minute)
	
	s.otps[phoneNumber] = &OTPData{
		OTP:       otp,
		ExpiresAt: expiresAt,
	}
	
	return nil
}

func (s *InMemoryOTPStorage) Get(ctx context.Context, phoneNumber, otp string) (bool, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	otpData, exists := s.otps[phoneNumber]
	if !exists {
		return false, errors.New("OTP not found")
	}

	if time.Now().After(otpData.ExpiresAt) {
		return false, errors.New("OTP expired")
	}

	if otpData.OTP != otp {
		return false, errors.New("invalid OTP")
	}

	return true, nil
}

func (s *InMemoryOTPStorage) Delete(ctx context.Context, phoneNumber string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.otps, phoneNumber)
	return nil
}

func (s *InMemoryOTPStorage) GetRequestCount(ctx context.Context, phoneNumber string) (int, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	requestData, exists := s.requests[phoneNumber]
	if !exists {
		return 0, nil
	}

	// Check if we're still within the rate limit window (10 minutes)
	if time.Since(requestData.LastRequestAt) > 10*time.Minute {
		return 0, nil
	}

	return requestData.RequestCount, nil
}

func (s *InMemoryOTPStorage) IncrementRequestCount(ctx context.Context, phoneNumber string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	requestData, exists := s.requests[phoneNumber]
	if !exists {
		// Create new request data for this phone number
		requestData = &RequestData{
			RequestCount:  0,
			LastRequestAt: time.Now(),
		}
		s.requests[phoneNumber] = requestData
	}

	// Check if we're still within the rate limit window (10 minutes)
	if time.Since(requestData.LastRequestAt) > 10*time.Minute {
		// Reset counter for new window
		requestData.RequestCount = 0
		requestData.LastRequestAt = time.Now()
	}

	requestData.RequestCount++
	return nil
}

func (s *InMemoryOTPStorage) cleanupExpiredOTPs() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mutex.Lock()
		now := time.Now()
		for phoneNumber, otpData := range s.otps {
			if now.After(otpData.ExpiresAt) {
				delete(s.otps, phoneNumber)
			}
		}
		s.mutex.Unlock()
	}
}

// GenerateOTP generates a random 6-digit OTP
func GenerateOTP() string {
	rand.Seed(time.Now().UnixNano())
	otp := rand.Intn(900000) + 100000 // 100000 to 999999
	return fmt.Sprintf("%06d", otp)
}

// GetStoredOTP returns the stored OTP for testing purposes
func (s *InMemoryOTPStorage) GetStoredOTP(ctx context.Context, phoneNumber string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	otpData, exists := s.otps[phoneNumber]
	if !exists {
		return "", errors.New("OTP not found")
	}

	return otpData.OTP, nil
}
