package testutil

import (
	"time"

	"agora/backend/internal/models"

	"github.com/google/uuid"
)

// CreateTestUser creates a test user
func CreateTestUser() *models.User {
	return &models.User{
		ID:        uuid.New().String(),
		Email:     "test@example.com",
		Password:  "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // "password"
		Name:      "Test User",
		Role:      models.RoleBuyer,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateTestSeller creates a test seller user
func CreateTestSeller() *models.User {
	user := CreateTestUser()
	user.Role = models.RoleSeller
	user.Email = "seller@example.com"
	return user
}

// CreateTestCategory creates a test category
func CreateTestCategory() *models.Category {
	return &models.Category{
		ID:          uuid.New().String(),
		Name:        "Test Category",
		Slug:        "test-category",
		Description: "Test category description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// CreateTestProduct creates a test product
func CreateTestProduct(categoryID, sellerID string) *models.Product {
	return &models.Product{
		ID:               uuid.New().String(),
		Name:             "Test Product",
		Description:      "Test product description",
		ShortDescription: "Short desc",
		Price:            99.99,
		Stock:            100,
		CategoryID:       categoryID,
		SellerID:         sellerID,
		Images:           models.StringArray{"https://example.com/image.jpg"},
		SKU:              "TEST-SKU-" + uuid.New().String()[:8],
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

// CreateTestOrder creates a test order
func CreateTestOrder(userID string) *models.Order {
	return &models.Order{
		ID:              uuid.New().String(),
		OrderNumber:     "ORD-" + uuid.New().String()[:8],
		UserID:          userID,
		Status:          models.OrderStatusPending,
		Subtotal:        199.98,
		Shipping:        10.0,
		Total:           209.98,
		PaymentMethod:   models.PaymentMethodCrypto,
		PaymentCurrency: "BTC",
		ShippingAddress: models.Address{
			FirstName: "Test",
			LastName:  "User",
			Address:   "123 Test St",
			City:      "Test City",
			State:     "TS",
			ZipCode:   "12345",
			Country:   "US",
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateTestOrderItem creates a test order item
func CreateTestOrderItem(orderID, productID string) *models.OrderItem {
	return &models.OrderItem{
		ID:        uuid.New().String(),
		OrderID:   orderID,
		ProductID: productID,
		Quantity:  2,
		Price:     99.99,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateTestReview creates a test review
func CreateTestReview(userID, productID string) *models.Review {
	return &models.Review{
		ID:        uuid.New().String(),
		UserID:    userID,
		ProductID: productID,
		Rating:    5,
		Comment:   "Great product!",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateTestPayment creates a test payment
func CreateTestPayment(orderID string) *models.Payment {
	return &models.Payment{
		ID:            uuid.New().String(),
		OrderID:       orderID,
		Amount:        199.98,
		Currency:      "BTC",
		Status:        "pending",
		TransactionID: "test-tx-id",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}
