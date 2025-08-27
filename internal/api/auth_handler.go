package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mmcomp/dekamond/internal/models"
	"github.com/mmcomp/dekamond/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RequestOTP godoc
// @Summary Request OTP for phone number
// @Description Generate and send OTP to the specified phone number. The OTP will be printed to console for development purposes and expires after 2 minutes.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.RequestOTPRequest true "Phone number for OTP generation"
// @Success 200 {object} models.RequestOTPResponse "OTP sent successfully"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 429 {object} ErrorResponse "Rate limit exceeded (max 3 requests per 10 minutes)"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /auth/request-otp [post]
// @Example {json} Request:
//
//	{
//	  "phone_number": "+1234567890"
//	}
//
// @Example {json} Success Response:
//
//	{
//	  "message": "OTP sent successfully",
//	  "phone_number": "+1234567890"
//	}
func (h *AuthHandler) RequestOTP(c *gin.Context) {
	var req models.RequestOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body",
		})
		return
	}

	err := h.authService.RequestOTP(c.Request.Context(), req.PhoneNumber)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "rate limit exceeded. Please try again later" {
			status = http.StatusTooManyRequests
		}

		c.JSON(status, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.RequestOTPResponse{
		Message:     "OTP sent successfully",
		PhoneNumber: req.PhoneNumber,
	})
}

// VerifyOTP godoc
// @Summary Verify OTP and authenticate user
// @Description Verify the provided OTP and authenticate/register the user. If the user doesn't exist, a new account will be created automatically.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.VerifyOTPRequest true "Phone number and OTP for verification"
// @Success 200 {object} models.VerifyOTPResponse "Authentication successful"
// @Failure 400 {object} ErrorResponse "Invalid request body"
// @Failure 401 {object} ErrorResponse "Invalid or expired OTP"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /auth/verify-otp [post]
// @Example {json} Request:
//
//	{
//	  "phone_number": "+1234567890",
//	  "otp": "123456"
//	}
//
// @Example {json} Success Response:
//
//	{
//	  "message": "Login successful",
//	  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
//	  "user": {
//	    "id": "uuid-here",
//	    "phone_number": "+1234567890",
//	    "registered_at": "2024-01-01T00:00:00Z",
//	    "last_login_at": "2024-01-01T00:00:00Z"
//	  },
//	  "is_new_user": false
//	}
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req models.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body",
		})
		return
	}

	response, err := h.authService.VerifyOTP(c.Request.Context(), req.PhoneNumber, req.OTP)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "invalid OTP" || err.Error() == "OTP expired" || err.Error() == "OTP not found" {
			status = http.StatusUnauthorized
		}

		c.JSON(status, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}
