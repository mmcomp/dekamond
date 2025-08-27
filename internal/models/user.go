package models

import (
	"time"
)

type User struct {
	ID           string     `json:"id"`
	PhoneNumber  string     `json:"phone_number"`
	RegisteredAt time.Time  `json:"registered_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

type CreateUserRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}

type UserResponse struct {
	ID           string     `json:"id"`
	PhoneNumber  string     `json:"phone_number"`
	RegisteredAt time.Time  `json:"registered_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

type UserListResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

type SearchUsersRequest struct {
	PhoneNumber string `form:"phone_number"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"page_size,default=10"`
}
