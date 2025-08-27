package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/mmcomp/dekamond/docs" // Import generated Swagger docs
	"github.com/mmcomp/dekamond/internal/api"
	"github.com/mmcomp/dekamond/internal/config"
	"github.com/mmcomp/dekamond/internal/service"
	"github.com/mmcomp/dekamond/internal/storage"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Dekamond OTP Authentication Service
// @version         1.0
// @description     A secure OTP-based authentication and user management service built in Go
// @description     Features include OTP generation, verification, user registration, and management
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @tag.name auth
// @tag.description Authentication operations including OTP request and verification

// @tag.name users
// @tag.description User management operations including retrieval and listing

// @tag.name health
// @tag.description Health check and service status endpoints

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize storage
	userStorage := storage.NewInMemoryUserStorage()
	otpStorage := storage.NewInMemoryOTPStorage()

	// Initialize services
	authService := service.NewAuthService(userStorage, otpStorage, cfg)
	userService := service.NewUserService(userStorage)

	// Initialize API handlers
	authHandler := api.NewAuthHandler(authService)
	userHandler := api.NewUserHandler(userService)

	// Setup router
	router := gin.Default()

	// API routes
	apiV1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := apiV1.Group("/auth")
		{
			auth.POST("/request-otp", authHandler.RequestOTP)
			auth.POST("/verify-otp", authHandler.VerifyOTP)
		}

		// User routes (protected)
		users := apiV1.Group("/users")
		users.Use(api.AuthMiddleware(cfg.JWTSecret))
		{
			users.GET("/", userHandler.GetUsers)
			users.GET("/:id", userHandler.GetUser)
		}
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	// @Summary Health check endpoint
	// @Description Check if the service is running and healthy
	// @Tags health
	// @Accept json
	// @Produce json
	// @Success 200 {object} map[string]string "Service status"
	// @Router /health [get]
	// @Example {json} Success Response:
	//   {
	//     "status": "ok"
	//   }
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
