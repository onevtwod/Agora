package repository

import (
	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// PaymentRepository handles payment database operations
type PaymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository() *PaymentRepository {
	return &PaymentRepository{
		db: database.GetDB(),
	}
}

// Create creates a new payment
func (r *PaymentRepository) Create(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

// GetByOrderID gets a payment by order ID
func (r *PaymentRepository) GetByOrderID(orderID string) (*models.Payment, error) {
	var payment models.Payment
	err := r.db.Where("order_id = ?", orderID).First(&payment).Error
	return &payment, err
}

// Update updates a payment
func (r *PaymentRepository) Update(payment *models.Payment) error {
	return r.db.Save(payment).Error
}

// UpdateStatus updates payment status
func (r *PaymentRepository) UpdateStatus(orderID string, status models.PaymentStatus, transactionID string, confirmations int) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if transactionID != "" {
		updates["transaction_id"] = transactionID
	}
	if confirmations > 0 {
		updates["confirmations"] = confirmations
	}
	return r.db.Model(&models.Payment{}).Where("order_id = ?", orderID).Updates(updates).Error
}
