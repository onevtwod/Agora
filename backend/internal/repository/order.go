package repository

import (
	"fmt"

	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// OrderRepository handles order database operations
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		db: database.GetDB(),
	}
}

// Create creates a new order
func (r *OrderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

// CreateWithItems creates an order with items in a transaction
func (r *OrderRepository) CreateWithItems(order *models.Order, items []models.OrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Create order
		if err := tx.Create(order).Error; err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		// Create order items
		for i := range items {
			items[i].OrderID = order.ID
			if err := tx.Create(&items[i]).Error; err != nil {
				return fmt.Errorf("failed to create order item: %w", err)
			}
		}

		return nil
	})
}

// GetByID gets an order by ID
func (r *OrderRepository) GetByID(id string) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("User").Preload("Items.Product").Preload("Payment").
		Where("id = ?", id).First(&order).Error
	return &order, err
}

// GetByOrderNumber gets an order by order number
func (r *OrderRepository) GetByOrderNumber(orderNumber string) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("User").Preload("Items.Product").Preload("Payment").
		Where("order_number = ?", orderNumber).First(&order).Error
	return &order, err
}

// GetByUserID gets orders by user ID
func (r *OrderRepository) GetByUserID(userID string, page, limit int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.Preload("Items.Product").Preload("Payment").
		Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&orders).Error

	return orders, total, err
}

// GetBySellerID gets orders for a seller's products
func (r *OrderRepository) GetBySellerID(sellerID string, page, limit int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{}).
		Joins("JOIN order_items ON orders.id = order_items.order_id").
		Joins("JOIN products ON order_items.product_id = products.id").
		Where("products.seller_id = ?", sellerID).
		Group("orders.id")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.Preload("User").Preload("Items.Product").Preload("Payment").
		Order("orders.created_at DESC").
		Offset(offset).Limit(limit).Find(&orders).Error

	return orders, total, err
}

// Update updates an order
func (r *OrderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}

// UpdateStatus updates order status
func (r *OrderRepository) UpdateStatus(id string, status models.OrderStatus, trackingNumber string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if trackingNumber != "" {
		updates["tracking_number"] = trackingNumber
	}
	return r.db.Model(&models.Order{}).Where("id = ?", id).Updates(updates).Error
}
