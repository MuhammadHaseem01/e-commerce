package types

import (
	"time"
)

// Base entity interface
type BaseEntity struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// User related types
type User struct {
	BaseEntity
	Email     string   `json:"email" gorm:"uniqueIndex;not null"`
	Username  string   `json:"username" gorm:"uniqueIndex;not null"`
	Password  string   `json:"-" gorm:"not null"` // Hidden from JSON
	FirstName string   `json:"first_name" gorm:"not null"`
	LastName  string   `json:"last_name" gorm:"not null"`
	Phone     *string  `json:"phone"`
	IsActive  bool     `json:"is_active" gorm:"default:true"`
	Role      UserRole `json:"role" gorm:"default:'customer'"`
	Avatar    *string  `json:"avatar"`
}

type UserRole string

const (
	UserRoleCustomer  UserRole = "customer"
	UserRoleAdmin     UserRole = "admin"
	UserRoleModerator UserRole = "moderator"
)

type UserRegistration struct {
	Email     string `json:"email" binding:"required,email"`
	Username  string `json:"username" binding:"required,min=3,max=50"`
	Password  string `json:"password" binding:"required,min=8"`
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Phone     string `json:"phone"`
}

type UserLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserProfile struct {
	ID        string   `json:"id"`
	Email     string   `json:"email"`
	Username  string   `json:"username"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Phone     *string  `json:"phone"`
	Avatar    *string  `json:"avatar"`
	Role      UserRole `json:"role"`
}

// Product related types
type Product struct {
	BaseEntity
	Name          string             `json:"name" gorm:"not null"`
	Description   string             `json:"description" gorm:"type:text"`
	Price         float64            `json:"price" gorm:"not null"`
	Currency      string             `json:"currency" gorm:"default:'USD'"`
	CategoryID    string             `json:"category_id" gorm:"type:uuid;not null"`
	Brand         *string            `json:"brand"`
	SKU           string             `json:"sku" gorm:"uniqueIndex;not null"`
	StockQuantity int                `json:"stock_quantity" gorm:"default:0"`
	Images        []string           `json:"images" gorm:"type:text[]"`
	Attributes    []ProductAttribute `json:"attributes" gorm:"foreignKey:ProductID"`
	IsActive      bool               `json:"is_active" gorm:"default:true"`
	Tags          []string           `json:"tags" gorm:"type:text[]"`
	Category      Category           `json:"category" gorm:"foreignKey:CategoryID"`
}

type ProductAttribute struct {
	ID        string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProductID string `json:"product_id" gorm:"type:uuid;not null"`
	Name      string `json:"name" gorm:"not null"`
	Value     string `json:"value" gorm:"not null"`
}

type Category struct {
	BaseEntity
	Name        string     `json:"name" gorm:"not null"`
	Description *string    `json:"description"`
	ParentID    *string    `json:"parent_id" gorm:"type:uuid"`
	Image       *string    `json:"image"`
	IsActive    bool       `json:"is_active" gorm:"default:true"`
	Parent      *Category  `json:"parent" gorm:"foreignKey:ParentID"`
	Children    []Category `json:"children" gorm:"foreignKey:ParentID"`
}

type ProductSearchFilters struct {
	CategoryID *string  `json:"category_id"`
	MinPrice   *float64 `json:"min_price"`
	MaxPrice   *float64 `json:"max_price"`
	Brand      *string  `json:"brand"`
	Tags       []string `json:"tags"`
	InStock    *bool    `json:"in_stock"`
	SortBy     string   `json:"sort_by" binding:"omitempty,oneof=price name created_at popularity"`
	SortOrder  string   `json:"sort_order" binding:"omitempty,oneof=asc desc"`
	Page       int      `json:"page" binding:"min=1"`
	Limit      int      `json:"limit" binding:"min=1,max=100"`
}

// Cart related types
type CartItem struct {
	ID        string  `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	CartID    string  `json:"cart_id" gorm:"type:uuid;not null"`
	ProductID string  `json:"product_id" gorm:"type:uuid;not null"`
	Quantity  int     `json:"quantity" gorm:"not null;min=1"`
	Price     float64 `json:"price" gorm:"not null"`
	Currency  string  `json:"currency" gorm:"default:'USD'"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID"`
}

type Cart struct {
	BaseEntity
	UserID   string     `json:"user_id" gorm:"type:uuid;not null;uniqueIndex"`
	Items    []CartItem `json:"items" gorm:"foreignKey:CartID"`
	Total    float64    `json:"total" gorm:"default:0"`
	Currency string     `json:"currency" gorm:"default:'USD'"`
}

type AddToCartRequest struct {
	ProductID string `json:"product_id" binding:"required,uuid"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type UpdateCartItemRequest struct {
	ProductID string `json:"product_id" binding:"required,uuid"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

// Order related types
type Order struct {
	BaseEntity
	UserID            string         `json:"user_id" gorm:"type:uuid;not null"`
	Items             []OrderItem    `json:"items" gorm:"foreignKey:OrderID"`
	Total             float64        `json:"total" gorm:"not null"`
	Currency          string         `json:"currency" gorm:"default:'USD'"`
	Status            OrderStatus    `json:"status" gorm:"default:'pending'"`
	ShippingAddress   Address        `json:"shipping_address" gorm:"embedded"`
	BillingAddress    Address        `json:"billing_address" gorm:"embedded"`
	PaymentMethod     PaymentMethod  `json:"payment_method" gorm:"not null"`
	PaymentStatus     PaymentStatus  `json:"payment_status" gorm:"default:'pending'"`
	ShippingMethod    ShippingMethod `json:"shipping_method" gorm:"embedded"`
	TrackingNumber    *string        `json:"tracking_number"`
	EstimatedDelivery *time.Time     `json:"estimated_delivery"`
	User              User           `json:"user" gorm:"foreignKey:UserID"`
}

type OrderItem struct {
	ID        string  `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrderID   string  `json:"order_id" gorm:"type:uuid;not null"`
	ProductID string  `json:"product_id" gorm:"type:uuid;not null"`
	Name      string  `json:"name" gorm:"not null"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	Price     float64 `json:"price" gorm:"not null"`
	Currency  string  `json:"currency" gorm:"default:'USD'"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID"`
}

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

type Address struct {
	Street  string `json:"street" gorm:"not null"`
	City    string `json:"city" gorm:"not null"`
	State   string `json:"state" gorm:"not null"`
	ZipCode string `json:"zip_code" gorm:"not null"`
	Country string `json:"country" gorm:"not null"`
}

type PaymentMethod string

const (
	PaymentMethodCreditCard   PaymentMethod = "credit_card"
	PaymentMethodDebitCard    PaymentMethod = "debit_card"
	PaymentMethodPayPal       PaymentMethod = "paypal"
	PaymentMethodStripe       PaymentMethod = "stripe"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
)

type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

type ShippingMethod struct {
	ID            string  `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name          string  `json:"name" gorm:"not null"`
	Price         float64 `json:"price" gorm:"not null"`
	Currency      string  `json:"currency" gorm:"default:'USD'"`
	EstimatedDays int     `json:"estimated_days" gorm:"not null"`
}

// Payment related types
type Payment struct {
	BaseEntity
	OrderID         string        `json:"order_id" gorm:"type:uuid;not null"`
	UserID          string        `json:"user_id" gorm:"type:uuid;not null"`
	Amount          float64       `json:"amount" gorm:"not null"`
	Currency        string        `json:"currency" gorm:"default:'USD'"`
	Method          PaymentMethod `json:"method" gorm:"not null"`
	Status          PaymentStatus `json:"status" gorm:"default:'pending'"`
	TransactionID   *string       `json:"transaction_id"`
	GatewayResponse interface{}   `json:"gateway_response" gorm:"type:jsonb"`
	RefundAmount    *float64      `json:"refund_amount"`
	RefundReason    *string       `json:"refund_reason"`
	Order           Order         `json:"order" gorm:"foreignKey:OrderID"`
	User            User          `json:"user" gorm:"foreignKey:UserID"`
}

type PaymentRequest struct {
	OrderID        string        `json:"order_id" binding:"required,uuid"`
	Amount         float64       `json:"amount" binding:"required,gt=0"`
	Currency       string        `json:"currency" binding:"required"`
	Method         PaymentMethod `json:"method" binding:"required"`
	PaymentDetails interface{}   `json:"payment_details" binding:"required"`
}

type CreditCardDetails struct {
	CardNumber     string `json:"card_number" binding:"required"`
	ExpiryMonth    int    `json:"expiry_month" binding:"required,min=1,max=12"`
	ExpiryYear     int    `json:"expiry_year" binding:"required,min=2024"`
	CVV            string `json:"cvv" binding:"required,len=3,4"`
	CardholderName string `json:"cardholder_name" binding:"required"`
}

type PayPalDetails struct {
	Email string `json:"email" binding:"required,email"`
}

// Notification related types
type Notification struct {
	BaseEntity
	UserID   string           `json:"user_id" gorm:"type:uuid;not null"`
	Type     NotificationType `json:"type" gorm:"not null"`
	Title    string           `json:"title" gorm:"not null"`
	Message  string           `json:"message" gorm:"not null"`
	IsRead   bool             `json:"is_read" gorm:"default:false"`
	Metadata interface{}      `json:"metadata" gorm:"type:jsonb"`
	User     User             `json:"user" gorm:"foreignKey:UserID"`
}

type NotificationType string

const (
	NotificationTypeOrderConfirmation NotificationType = "order_confirmation"
	NotificationTypeOrderShipped      NotificationType = "order_shipped"
	NotificationTypeOrderDelivered    NotificationType = "order_delivered"
	NotificationTypePaymentSuccess    NotificationType = "payment_success"
	NotificationTypePaymentFailed     NotificationType = "payment_failed"
	NotificationTypeAccountUpdate     NotificationType = "account_update"
	NotificationTypePromotional       NotificationType = "promotional"
)

type EmailNotification struct {
	To       string      `json:"to" binding:"required,email"`
	Subject  string      `json:"subject" binding:"required"`
	Template string      `json:"template" binding:"required"`
	Data     interface{} `json:"data" binding:"required"`
}

type SMSNotification struct {
	To      string `json:"to" binding:"required"`
	Message string `json:"message" binding:"required"`
}

// API Response types
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Message   string      `json:"message,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// Error types
type APIError struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type ErrorCode string

const (
	ErrorCodeValidationError     ErrorCode = "VALIDATION_ERROR"
	ErrorCodeAuthenticationError ErrorCode = "AUTHENTICATION_ERROR"
	ErrorCodeAuthorizationError  ErrorCode = "AUTHORIZATION_ERROR"
	ErrorCodeNotFound            ErrorCode = "NOT_FOUND"
	ErrorCodeConflict            ErrorCode = "CONFLICT"
	ErrorCodeInternalError       ErrorCode = "INTERNAL_ERROR"
	ErrorCodeServiceUnavailable  ErrorCode = "SERVICE_UNAVAILABLE"
)

// Health check types
type HealthCheck struct {
	Service   string                 `json:"service"`
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// Service discovery types
type ServiceInfo struct {
	Name     string      `json:"name"`
	Version  string      `json:"version"`
	Host     string      `json:"host"`
	Port     int         `json:"port"`
	Health   HealthCheck `json:"health"`
	Metadata interface{} `json:"metadata,omitempty"`
}

// Event types for inter-service communication
type DomainEvent struct {
	ID            string      `json:"id"`
	Type          string      `json:"type"`
	AggregateID   string      `json:"aggregate_id"`
	AggregateType string      `json:"aggregate_type"`
	Data          interface{} `json:"data"`
	Timestamp     time.Time   `json:"timestamp"`
	Version       int         `json:"version"`
}

type EventType string

const (
	EventTypeUserCreated        EventType = "user.created"
	EventTypeUserUpdated        EventType = "user.updated"
	EventTypeProductCreated     EventType = "product.created"
	EventTypeProductUpdated     EventType = "product.updated"
	EventTypeOrderCreated       EventType = "order.created"
	EventTypeOrderStatusChanged EventType = "order.status_changed"
	EventTypePaymentProcessed   EventType = "payment.processed"
	EventTypeCartUpdated        EventType = "cart.updated"
)
