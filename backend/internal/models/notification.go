package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeOrderCreated      NotificationType = "order_created"
	NotificationTypeOrderStatusChanged NotificationType = "order_status_changed"
	NotificationTypePaymentConfirmed  NotificationType = "payment_confirmed"
	NotificationTypeReviewReceived     NotificationType = "review_received"
	NotificationTypeProductUpdated     NotificationType = "product_updated"
	NotificationTypeLowStock           NotificationType = "low_stock"
	NotificationTypePromotional        NotificationType = "promotional"
)

// NotificationChannel represents the delivery channel
type NotificationChannel string

const (
	NotificationChannelPush   NotificationChannel = "push"
	NotificationChannelEmail  NotificationChannel = "email"
	NotificationChannelSMS    NotificationChannel = "sms"
	NotificationChannelInApp NotificationChannel = "in_app"
)

// Notification represents a notification in the system
type Notification struct {
	ID        string             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID    string             `gorm:"type:uuid;not null;index" json:"userId"`
	Type      NotificationType   `gorm:"type:varchar(50);not null;index" json:"type"`
	Channel   NotificationChannel `gorm:"type:varchar(20);not null;index" json:"channel"`
	Title     string             `gorm:"type:varchar(255);not null" json:"title"`
	Message   string             `gorm:"type:text;not null" json:"message"`
	Data      NotificationData `gorm:"type:jsonb" json:"data,omitempty"`
	Read      bool               `gorm:"default:false;index" json:"read"`
	SentAt    *time.Time         `json:"sentAt,omitempty"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	DeletedAt gorm.DeletedAt     `gorm:"index" json:"-"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (Notification) TableName() string {
	return "notifications"
}

// NotificationData represents the JSONB data field
type NotificationData map[string]interface{}

// Value implements the driver.Valuer interface
func (n NotificationData) Value() (driver.Value, error) {
	if n == nil {
		return nil, nil
	}
	return json.Marshal(n)
}

// Scan implements the sql.Scanner interface
func (n *NotificationData) Scan(value interface{}) error {
	if value == nil {
		*n = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, n)
}

