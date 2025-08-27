package storage

import (
	"context"

	"github.com/mmcomp/dekamond/internal/models"
)

type UserStorage interface {
	Create(ctx context.Context, user *models.User) error
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	List(ctx context.Context, phoneNumber string, page, pageSize int) (*models.UserListResponse, error)
}

type OTPStorage interface {
	Store(ctx context.Context, phoneNumber, otp string, expiryMinutes int) error
	Get(ctx context.Context, phoneNumber, otp string) (bool, error)
	Delete(ctx context.Context, phoneNumber string) error
	GetRequestCount(ctx context.Context, phoneNumber string) (int, error)
	IncrementRequestCount(ctx context.Context, phoneNumber string) error
}
