package types

import (
	"time"

	"github.com/google/uuid"
)

// BaseEntity represents common fields for all entities
type BaseEntity struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CreatedAt time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
}

// User represents a user in the system
type User struct {
	BaseEntity
	Email           string     `json:"email" gorm:"uniqueIndex;not null"`
	Password        string     `json:"-" gorm:"not null"`
	FirstName       string     `json:"first_name" gorm:"not null"`
	LastName        string     `json:"last_name" gorm:"not null"`
	Phone           string     `json:"phone"`
	Role            UserRole   `json:"role" gorm:"type:varchar(20);default:'customer'"`
	IsActive        bool       `json:"is_active" gorm:"default:true"`
	EmailVerified   bool       `json:"email_verified" gorm:"default:false"`
	PhoneVerified   bool       `json:"phone_verified" gorm:"default:false"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	ProfileImageURL string     `json:"profile_image_url"`
}

// UserRole represents user roles
type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleCustomer UserRole = "customer"
	RoleVendor   UserRole = "vendor"
)

// UserSession represents user login sessions
type UserSession struct {
	BaseEntity
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
}

// UserAddress represents user addresses
type UserAddress struct {
	BaseEntity
	UserID       uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	Type         string    `json:"type" gorm:"type:varchar(20);not null"` // billing, shipping
	FirstName    string    `json:"first_name" gorm:"not null"`
	LastName     string    `json:"last_name" gorm:"not null"`
	Company      string    `json:"company"`
	AddressLine1 string    `json:"address_line1" gorm:"not null"`
	AddressLine2 string    `json:"address_line2"`
	City         string    `json:"city" gorm:"not null"`
	State        string    `json:"state" gorm:"not null"`
	PostalCode   string    `json:"postal_code" gorm:"not null"`
	Country      string    `json:"country" gorm:"not null"`
	Phone        string    `json:"phone"`
	IsDefault    bool      `json:"is_default" gorm:"default:false"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	BaseEntity
	UserID             uuid.UUID `json:"user_id" gorm:"type:uuid;not null;uniqueIndex"`
	Language           string    `json:"language" gorm:"default:'en'"`
	Currency           string    `json:"currency" gorm:"default:'USD'"`
	Timezone           string    `json:"timezone" gorm:"default:'UTC'"`
	EmailNotifications bool      `json:"email_notifications" gorm:"default:true"`
	SMSNotifications   bool      `json:"sms_notifications" gorm:"default:false"`
	MarketingEmails    bool      `json:"marketing_emails" gorm:"default:false"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta represents pagination metadata
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// APIError represents an API error
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// HealthCheck represents service health status
type HealthCheck struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Services  map[string]string `json:"services,omitempty"`
	Version   string            `json:"version"`
}

// ServiceInfo represents service information
type ServiceInfo struct {
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	Uptime      string    `json:"uptime"`
}

// DomainEvent represents a domain event
type DomainEvent struct {
	ID        uuid.UUID   `json:"id"`
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
	Source    string      `json:"source"`
}
