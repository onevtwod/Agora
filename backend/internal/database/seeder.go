package database

import (
	"fmt"
	"log"
	"strings"
	"time"

	"agora/backend/internal/models"
	"agora/backend/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedDummyData populates the database with demo entities for local development.
// It is idempotent and skips seeding if products already exist.
func SeedDummyData() error {
	if DB == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		var productCount int64
		if err := tx.Model(&models.Product{}).Count(&productCount).Error; err != nil {
			return fmt.Errorf("failed to count products: %w", err)
		}

		if productCount > 0 {
			log.Println("Dummy data already present, skipping seed")
			return nil
		}

		now := time.Now()

		passwordHash, err := utils.HashPassword("Password123!")
		if err != nil {
			return fmt.Errorf("failed to hash seed password: %w", err)
		}

		// Seed users
		seller := models.User{
			ID:        uuid.NewString(),
			Email:     "seller@agora.test",
			Name:      "Demo Seller",
			Password:  passwordHash,
			Role:      models.RoleSeller,
			Rating:    4.8,
			Verified:  true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		buyer := models.User{
			ID:        uuid.NewString(),
			Email:     "buyer@agora.test",
			Name:      "Demo Buyer",
			Password:  passwordHash,
			Role:      models.RoleBuyer,
			Verified:  true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		admin := models.User{
			ID:        uuid.NewString(),
			Email:     "admin@agora.test",
			Name:      "Demo Admin",
			Password:  passwordHash,
			Role:      models.RoleAdmin,
			Verified:  true,
			CreatedAt: now,
			UpdatedAt: now,
		}

		if err := tx.Create(&[]models.User{seller, buyer, admin}).Error; err != nil {
			return fmt.Errorf("failed to seed users: %w", err)
		}

		// Seed categories
		categories := []models.Category{
			{
				ID:          uuid.NewString(),
				Name:        "Electronics",
				Slug:        "electronics",
				Description: "Laptops, phones, wearables, and other smart devices.",
				Image:       "https://images.agora-assets.test/categories/electronics.jpg",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			{
				ID:          uuid.NewString(),
				Name:        "Home & Living",
				Slug:        "home-living",
				Description: "Smart home gadgets and premium living essentials.",
				Image:       "https://images.agora-assets.test/categories/home.jpg",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			{
				ID:          uuid.NewString(),
				Name:        "Accessories",
				Slug:        "accessories",
				Description: "Everyday carry, wearables, and travel-ready tech.",
				Image:       "https://images.agora-assets.test/categories/accessories.jpg",
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		}

		if err := tx.Create(&categories).Error; err != nil {
			return fmt.Errorf("failed to seed categories: %w", err)
		}

		categoryIndex := func(slug string) string {
			for _, c := range categories {
				if c.Slug == slug {
					return c.ID
				}
			}
			return ""
		}

		// Seed products
		products := []models.Product{
			{
				ID:               uuid.NewString(),
				Name:             "Hyperion X1 Ultrabook",
				Description:      "14-inch carbon-fiber ultrabook with 16-core CPU, 32GB RAM, and dual battery system.",
				ShortDescription: "Featherweight powerhouse laptop.",
				Price:            1899.00,
				PriceCrypto: models.PriceCrypto{
					BTC:  0.027,
					ETH:  0.41,
					USDT: 1899.00,
				},
				Images: models.StringArray{
					"https://images.agora-assets.test/products/hyperion-x1/main.jpg",
					"https://images.agora-assets.test/products/hyperion-x1/side.jpg",
				},
				CategoryID:     categoryIndex("electronics"),
				SellerID:       seller.ID,
				Stock:          25,
				SKU:            "AG-ELEC-001",
				Rating:         4.9,
				ReviewCount:    12,
				Specifications: models.Specifications{"cpu": "Zen 5 Max 16c", "ram": "32GB LPDDR5X", "storage": "1TB NVMe", "display": "14\" Mini-LED"},
				Tags:           []string{"laptop", "premium", "ultrabook"},
				Views:          1420,
				Sales:          215,
				Revenue:        1899.00 * 215,
				CreatedAt:      now,
				UpdatedAt:      now,
			},
			{
				ID:               uuid.NewString(),
				Name:             "Astra Noise-Cancelling Headphones",
				Description:      "Adaptive ANC headphones with spatial audio and 60-hour battery life.",
				ShortDescription: "Immersive studio-grade audio anywhere.",
				Price:            399.00,
				PriceCrypto: models.PriceCrypto{
					BTC:  0.0057,
					ETH:  0.086,
					USDT: 399.00,
				},
				Images: models.StringArray{
					"https://images.agora-assets.test/products/astra-anc/main.jpg",
				},
				CategoryID:     categoryIndex("accessories"),
				SellerID:       seller.ID,
				Stock:          120,
				SKU:            "AG-ACC-002",
				Rating:         4.7,
				ReviewCount:    40,
				Specifications: models.Specifications{"battery": "60h", "anc": "adaptive", "drivers": "42mm"},
				Tags:           []string{"audio", "wireless", "anc"},
				Views:          980,
				Sales:          640,
				Revenue:        399.00 * 640,
				CreatedAt:      now,
				UpdatedAt:      now,
			},
			{
				ID:               uuid.NewString(),
				Name:             "Lumen Smart Lamp",
				Description:      "Matter-enabled smart lamp with tunable white and reactive scenes.",
				ShortDescription: "Design-first lighting for modern homes.",
				Price:            179.00,
				PriceCrypto: models.PriceCrypto{
					BTC:  0.0026,
					ETH:  0.038,
					USDT: 179.00,
				},
				Images: models.StringArray{
					"https://images.agora-assets.test/products/lumen-lamp/main.jpg",
				},
				CategoryID:     categoryIndex("home-living"),
				SellerID:       seller.ID,
				Stock:          80,
				SKU:            "AG-HOME-003",
				Rating:         4.6,
				ReviewCount:    25,
				Specifications: models.Specifications{"connectivity": "Matter, Thread, Wi-Fi", "lumens": "800", "scenes": 18},
				Tags:           []string{"smart-home", "lighting"},
				Views:          510,
				Sales:          210,
				Revenue:        179.00 * 210,
				CreatedAt:      now,
				UpdatedAt:      now,
			},
		}

		if err := tx.Create(&products).Error; err != nil {
			return fmt.Errorf("failed to seed products: %w", err)
		}

		// Seed a sample order with items and payment
		order := models.Order{
			ID:              uuid.NewString(),
			OrderNumber:     strings.ToUpper(fmt.Sprintf("ORD-%s", uuid.NewString()[:8])),
			UserID:          buyer.ID,
			ShippingAddress: models.Address{FirstName: "Demo", LastName: "Buyer", Address: "123 Market St", City: "Lisbon", State: "Lisboa", ZipCode: "1000-001", Country: "Portugal", Phone: "+3515550123"},
			BillingAddress:  &models.Address{FirstName: "Demo", LastName: "Buyer", Address: "123 Market St", City: "Lisbon", State: "Lisboa", ZipCode: "1000-001", Country: "Portugal", Phone: "+3515550123"},
			Subtotal:        products[0].Price + products[1].Price,
			Shipping:        25.00,
			Total:           products[0].Price + products[1].Price + 25.00,
			PaymentMethod:   models.PaymentMethodCrypto,
			PaymentCurrency: "USDT",
			Status:          models.OrderStatusProcessing,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		if err := tx.Create(&order).Error; err != nil {
			return fmt.Errorf("failed to seed order: %w", err)
		}

		orderItems := []models.OrderItem{
			{
				ID:        uuid.NewString(),
				OrderID:   order.ID,
				ProductID: products[0].ID,
				Quantity:  1,
				Price:     products[0].Price,
				Subtotal:  products[0].Price,
				CreatedAt: now,
				UpdatedAt: now,
			},
			{
				ID:        uuid.NewString(),
				OrderID:   order.ID,
				ProductID: products[1].ID,
				Quantity:  1,
				Price:     products[1].Price,
				Subtotal:  products[1].Price,
				CreatedAt: now,
				UpdatedAt: now,
			},
		}

		if err := tx.Create(&orderItems).Error; err != nil {
			return fmt.Errorf("failed to seed order items: %w", err)
		}

		payment := models.Payment{
			ID:                    uuid.NewString(),
			OrderID:               order.ID,
			Address:               "0xDemoPaymentAddress",
			Amount:                order.Total,
			Currency:              "USDT",
			Status:                models.PaymentStatusConfirmed,
			TransactionID:         "demo-transaction-001",
			Confirmations:         2,
			RequiredConfirmations: 1,
			QRCode:                "https://images.agora-assets.test/payments/qr-demo.png",
			ExpiresAt:             now.Add(2 * time.Hour),
			CreatedAt:             now,
			UpdatedAt:             now,
		}

		if err := tx.Create(&payment).Error; err != nil {
			return fmt.Errorf("failed to seed payment: %w", err)
		}

		review := models.Review{
			ID:               uuid.NewString(),
			ProductID:        products[0].ID,
			UserID:           buyer.ID,
			Rating:           5,
			Title:            "Productivity beast",
			Comment:          "The Hyperion X1 replaced my desktop. Battery life is phenomenal and keyboard feels amazing.",
			VerifiedPurchase: true,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		if err := tx.Create(&review).Error; err != nil {
			return fmt.Errorf("failed to seed review: %w", err)
		}

		log.Println("Dummy data seeded successfully")
		return nil
	})
}
