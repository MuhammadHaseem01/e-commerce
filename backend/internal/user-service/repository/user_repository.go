package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ecommerce/backend/internal/user-service/database"
	"github.com/ecommerce/backend/pkg/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: database.DB,
	}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(ctx context.Context, user *types.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetUserByID retrieves a user by ID
func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*types.User, error) {
	var user types.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by email
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*types.User, error) {
	var user types.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates a user
func (r *UserRepository) UpdateUser(ctx context.Context, user *types.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// DeleteUser deletes a user
func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.User{}, id).Error
}

// ListUsers retrieves a list of users with pagination
func (r *UserRepository) ListUsers(ctx context.Context, page, limit int) ([]types.User, int64, error) {
	var users []types.User
	var total int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).Model(&types.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// CreateUserSession creates a new user session
func (r *UserRepository) CreateUserSession(ctx context.Context, session *types.UserSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

// GetUserSessionByToken retrieves a user session by token
func (r *UserRepository) GetUserSessionByToken(ctx context.Context, token string) (*types.UserSession, error) {
	var session types.UserSession
	if err := r.db.WithContext(ctx).Where("token = ? AND is_active = ? AND expires_at > ?",
		token, true, time.Now()).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

// InvalidateUserSession invalidates a user session
func (r *UserRepository) InvalidateUserSession(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Model(&types.UserSession{}).
		Where("token = ?", token).
		Update("is_active", false).Error
}
