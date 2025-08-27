package service

import (
	"context"
	"fmt"

	"github.com/mmcomp/dekamond/internal/models"
	"github.com/mmcomp/dekamond/internal/storage"
)

type UserService struct {
	userStorage storage.UserStorage
}

func NewUserService(userStorage storage.UserStorage) *UserService {
	return &UserService{
		userStorage: userStorage,
	}
}

func (s *UserService) GetUser(ctx context.Context, userID string) (*models.UserResponse, error) {
	user, err := s.userStorage.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &models.UserResponse{
		ID:           user.ID,
		PhoneNumber:  user.PhoneNumber,
		RegisteredAt: user.RegisteredAt,
		LastLoginAt:  user.LastLoginAt,
	}, nil
}

func (s *UserService) GetUsers(ctx context.Context, phoneNumber string, page, pageSize int) (*models.UserListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	response, err := s.userStorage.List(ctx, phoneNumber, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return response, nil
}
