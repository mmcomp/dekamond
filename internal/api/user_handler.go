package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mmcomp/dekamond/internal/models"
	"github.com/mmcomp/dekamond/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUser godoc
// @Summary Get user by ID
// @Description Retrieve detailed information about a specific user by their unique identifier
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID (UUID)" example("550e8400-e29b-41d4-a716-446655440000")
// @Security BearerAuth
// @Success 200 {object} models.UserResponse "User details retrieved successfully"
// @Failure 400 {object} ErrorResponse "Invalid user ID format"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users/{id} [get]
// @Example {json} Success Response:
//
//	{
//	  "id": "550e8400-e29b-41d4-a716-446655440000",
//	  "phone_number": "+1234567890",
//	  "registered_at": "2024-01-01T00:00:00Z",
//	  "last_login_at": "2024-01-01T00:00:00Z"
//	}
func (h *UserHandler) GetUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "failed to get user: user not found" {
			status = http.StatusNotFound
		}

		c.JSON(status, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

// GetUsers godoc
// @Summary Get list of users
// @Description Retrieve a paginated list of users with optional filtering by phone number
// @Tags users
// @Accept json
// @Produce json
// @Param phone_number query string false "Filter users by phone number (partial match)" example("+123")
// @Param page query int false "Page number for pagination (default: 1, min: 1)" example(1)
// @Param page_size query int false "Number of users per page (default: 10, max: 100)" example(10)
// @Security BearerAuth
// @Success 200 {object} models.UserListResponse "Users retrieved successfully"
// @Failure 400 {object} ErrorResponse "Invalid query parameters"
// @Failure 401 {object} ErrorResponse "Unauthorized - Invalid or missing JWT token"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /users [get]
// @Example {json} Success Response:
//
//	{
//	  "users": [
//	    {
//	      "id": "550e8400-e29b-41d4-a716-446655440000",
//	      "phone_number": "+1234567890",
//	      "registered_at": "2024-01-01T00:00:00Z",
//	      "last_login_at": "2024-01-01T00:00:00Z"
//	    }
//	  ],
//	  "total": 1,
//	  "page": 1,
//	  "page_size": 10,
//	  "total_pages": 1
//	}
func (h *UserHandler) GetUsers(c *gin.Context) {
	var req models.SearchUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid query parameters",
		})
		return
	}

	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	response, err := h.userService.GetUsers(c.Request.Context(), req.PhoneNumber, req.Page, req.PageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}
