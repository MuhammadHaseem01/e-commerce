package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/ecommerce/backend/internal/user-service/config"
	"github.com/ecommerce/backend/internal/user-service/repository"
	"github.com/ecommerce/backend/pkg/types"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
	config   *config.Config
}

func NewUserService(userRepo *repository.UserRepository, config *config.Config) *UserService {
	return &UserService{
		userRepo: userRepo,
		config:   config,
	}
}

// RegisterUser registers a new user
func (s *UserService) RegisterUser(ctx context.Context, req *types.User) (*types.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &types.User{
		Email:     req.Email,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      types.RoleCustomer,
		IsActive:  true,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// LoginUser authenticates a user
func (s *UserService) LoginUser(ctx context.Context, email, password string) (*types.User, string, error) {
	// Get user by email
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", err
	}
	if user == nil {
		return nil, "", errors.New("invalid credentials")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, "", errors.New("user account is deactivated")
	}

	// Generate JWT token
	token, err := s.generateJWT(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", err
	}

	// Update last login
	user.LastLoginAt = &time.Time{}
	if err := s.userRepo.UpdateUser(ctx, user); err != nil {
		// Log error but don't fail login
	}

	return user, token, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*types.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(ctx context.Context, user *types.User) error {
	return s.userRepo.UpdateUser(ctx, user)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.DeleteUser(ctx, id)
}

// ListUsers retrieves a list of users
func (s *UserService) ListUsers(ctx context.Context, page, limit int) ([]types.User, int64, error) {
	return s.userRepo.ListUsers(ctx, page, limit)
}

// generateJWT generates a JWT token
func (s *UserService) generateJWT(userID uuid.UUID, email, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(s.config.JWT.Expiration).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWT.Secret))
}

// generateRandomToken generates a random token for sessions
func (s *UserService) generateRandomToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
