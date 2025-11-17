package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

// PaymentMethod represents payment method
type PaymentMethod string

const (
	PaymentMethodCrypto PaymentMethod = "crypto"
	PaymentMethodCard   PaymentMethod = "card"
)

// Address represents a shipping/billing address
type Address struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Address   string `json:"address"`
	City      string `json:"city"`
	State     string `json:"state"`
	ZipCode   string `json:"zipCode"`
	Country   string `json:"country"`
	Phone     string `json:"phone"`
}

// Value implements the driver.Valuer interface
func (a Address) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface
func (a *Address) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// Order represents an order in the system
type Order struct {
	ID             string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OrderNumber    string         `gorm:"uniqueIndex;not null" json:"orderNumber"`
	UserID         string         `gorm:"type:uuid;not null;index" json:"userId"`
	ShippingAddress Address       `gorm:"type:jsonb;not null" json:"shippingAddress"`
	BillingAddress *Address       `gorm:"type:jsonb" json:"billingAddress,omitempty"`
	Subtotal       float64        `gorm:"not null" json:"subtotal"`
	Shipping       float64        `gorm:"default:0" json:"shipping"`
	Total          float64        `gorm:"not null" json:"total"`
	PaymentMethod  PaymentMethod  `gorm:"type:varchar(20);not null" json:"paymentMethod"`
	PaymentCurrency string        `gorm:"type:varchar(10)" json:"paymentCurrency"`
	Status         OrderStatus    `gorm:"type:varchar(20);default:'pending'" json:"status"`
	TrackingNumber string         `json:"trackingNumber,omitempty"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User       User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Items      []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	Payment    *Payment    `gorm:"foreignKey:OrderID" json:"payment,omitempty"`
}

// TableName specifies the table name
func (Order) TableName() string {
	return "orders"
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OrderID   string    `gorm:"type:uuid;not null;index" json:"-"`
	ProductID string    `gorm:"type:uuid;not null;index" json:"-"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	Price     float64   `gorm:"not null" json:"price"`
	Subtotal  float64   `gorm:"not null" json:"subtotal"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	// Relationships
	Order   Order   `gorm:"foreignKey:OrderID" json:"-"`
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

// TableName specifies the table name
func (OrderItem) TableName() string {
	return "order_items"
}

