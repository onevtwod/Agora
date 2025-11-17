package models

import (
	"time"

	"gorm.io/gorm"
)

// PaymentStatus represents payment status
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusConfirmed  PaymentStatus = "confirmed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusExpired    PaymentStatus = "expired"
)

// Payment represents a payment for an order
type Payment struct {
	ID                  string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	OrderID             string         `gorm:"type:uuid;not null;uniqueIndex" json:"orderId"`
	Address             string         `gorm:"not null" json:"address"`
	Amount              float64        `gorm:"not null" json:"amount"`
	Currency            string         `gorm:"type:varchar(10);not null" json:"currency"`
	Status              PaymentStatus   `gorm:"type:varchar(20);default:'pending'" json:"status"`
	TransactionID       string         `json:"transactionId,omitempty"`
	Confirmations       int            `gorm:"default:0" json:"confirmations"`
	RequiredConfirmations int          `gorm:"default:1" json:"requiredConfirmations"`
	QRCode              string         `gorm:"type:text" json:"qrCode,omitempty"`
	ExpiresAt           time.Time      `json:"expiresAt"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Order Order `gorm:"foreignKey:OrderID" json:"-"`
}

// TableName specifies the table name
func (Payment) TableName() string {
	return "payments"
}

