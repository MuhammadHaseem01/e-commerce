package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ecommerce/backend/internal/user-service/config"
	"github.com/ecommerce/backend/internal/user-service/database"
	"github.com/ecommerce/backend/internal/user-service/handlers"
	"github.com/ecommerce/backend/internal/user-service/middleware"
	"github.com/ecommerce/backend/internal/user-service/repository"
	"github.com/ecommerce/backend/internal/user-service/services"
	"github.com/ecommerce/backend/pkg/types"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(os.Stdout)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Set log level
	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		logger.Warnf("Invalid log level %s, using info: %v", cfg.LogLevel, err)
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Initialize database
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	if err := database.RunMigrations(cfg.Database); err != nil {
		logger.Fatalf("Failed to run database migrations: %v", err)
	}

	// Initialize Redis client
	redisClient, err := database.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	profileRepo := repository.NewProfileRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo, redisClient, cfg)
	authService := services.NewAuthService(userRepo, redisClient, cfg)
	profileService := services.NewProfileService(profileRepo, redisClient)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	authHandler := handlers.NewAuthHandler(authService)
	profileHandler := handlers.NewProfileHandler(profileService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(redisClient)
	validationMiddleware := middleware.NewValidationMiddleware()
	loggingMiddleware := middleware.NewLoggingMiddleware(logger)

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware.LogRequest())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, types.HealthCheck{
			Service:   "user-service",
			Status:    "healthy",
			Timestamp: time.Now(),
			Details: map[string]interface{}{
				"database": "connected",
				"redis":    "connected",
				"version":  "1.0.0",
			},
		})
	})

	// API routes
	api := router.Group("/api/users")
	{
		// Public routes (no authentication required)
		api.POST("/register", rateLimitMiddleware.RateLimit(5, time.Minute), validationMiddleware.ValidateUserRegistration(), authHandler.Register)
		api.POST("/login", rateLimitMiddleware.RateLimit(5, time.Minute), validationMiddleware.ValidateUserLogin(), authHandler.Login)
		api.POST("/forgot-password", rateLimitMiddleware.RateLimit(3, time.Hour), validationMiddleware.ValidateEmail(), authHandler.ForgotPassword)
		api.POST("/reset-password", rateLimitMiddleware.RateLimit(3, time.Hour), validationMiddleware.ValidatePasswordReset(), authHandler.ResetPassword)
		api.POST("/verify-email", rateLimitMiddleware.RateLimit(5, time.Hour), validationMiddleware.ValidateEmailVerification(), authHandler.VerifyEmail)

		// Protected routes (authentication required)
		protected := api.Group("")
		protected.Use(authMiddleware.Authenticate())
		{
			// Profile management
			protected.GET("/profile", profileHandler.GetProfile)
			protected.PUT("/profile", rateLimitMiddleware.RateLimit(10, time.Minute), validationMiddleware.ValidateProfileUpdate(), profileHandler.UpdateProfile)
			protected.PUT("/password", rateLimitMiddleware.RateLimit(5, time.Hour), validationMiddleware.ValidatePasswordChange(), profileHandler.ChangePassword)
			protected.DELETE("/account", rateLimitMiddleware.RateLimit(1, time.Hour), profileHandler.DeleteAccount)

			// User management (admin only)
			admin := protected.Group("")
			admin.Use(authMiddleware.RequireRole([]string{"admin"}))
			{
				admin.GET("", userHandler.GetAllUsers)
				admin.GET("/:id", userHandler.GetUserByID)
				admin.PUT("/:id", rateLimitMiddleware.RateLimit(10, time.Minute), validationMiddleware.ValidateUserUpdate(), userHandler.UpdateUser)
				admin.DELETE("/:id", rateLimitMiddleware.RateLimit(5, time.Hour), userHandler.DeleteUser)
			}
		}
	}

	// Start server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Infof("Starting User Service on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down User Service...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown: %v", err)
	}

	logger.Info("User Service exited")
}
