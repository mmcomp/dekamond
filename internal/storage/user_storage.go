package storage

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mmcomp/dekamond/internal/models"
)

type InMemoryUserStorage struct {
	users map[string]*models.User
	mutex sync.RWMutex
}

func NewInMemoryUserStorage() *InMemoryUserStorage {
	return &InMemoryUserStorage{
		users: make(map[string]*models.User),
	}
}

func (s *InMemoryUserStorage) Create(ctx context.Context, user *models.User) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	if user.RegisteredAt.IsZero() {
		user.RegisteredAt = time.Now()
	}

	s.users[user.ID] = user
	return nil
}

func (s *InMemoryUserStorage) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, user := range s.users {
		if user.PhoneNumber == phoneNumber {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (s *InMemoryUserStorage) GetByID(ctx context.Context, id string) (*models.User, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *InMemoryUserStorage) Update(ctx context.Context, user *models.User) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.users[user.ID]; !exists {
		return errors.New("user not found")
	}

	s.users[user.ID] = user
	return nil
}

func (s *InMemoryUserStorage) List(ctx context.Context, phoneNumber string, page, pageSize int) (*models.UserListResponse, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var filteredUsers []*models.User
	for _, user := range s.users {
		if phoneNumber == "" || user.PhoneNumber == phoneNumber {
			filteredUsers = append(filteredUsers, user)
		}
	}

	total := len(filteredUsers)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= total {
		start = total
	}
	if end > total {
		end = total
	}

	var users []models.UserResponse
	for i := start; i < end; i++ {
		user := filteredUsers[i]
		users = append(users, models.UserResponse{
			ID:            user.ID,
			PhoneNumber:   user.PhoneNumber,
			RegisteredAt:  user.RegisteredAt,
			LastLoginAt:   user.LastLoginAt,
		})
	}

	totalPages := (total + pageSize - 1) / pageSize

	return &models.UserListResponse{
		Users:      users,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}
