package repository

import (
	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// ProductRepository handles product database operations
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		db: database.GetDB(),
	}
}

// NewProductRepositoryWithDB creates a new product repository with a specific database connection
func NewProductRepositoryWithDB(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

// Create creates a new product
func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

// GetByID gets a product by ID
func (r *ProductRepository) GetByID(id string) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Category").Preload("Seller").Where("id = ?", id).First(&product).Error
	return &product, err
}

// List gets a paginated list of products with filters
func (r *ProductRepository) List(page, limit int, filters map[string]interface{}) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Preload("Category").Preload("Seller")

	// Apply filters
	if categoryID, ok := filters["category_id"].(string); ok && categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	if search, ok := filters["search"].(string); ok && search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if minPrice, ok := filters["min_price"].(float64); ok {
		query = query.Where("price >= ?", minPrice)
	}

	if maxPrice, ok := filters["max_price"].(float64); ok {
		query = query.Where("price <= ?", maxPrice)
	}

	if inStock, ok := filters["in_stock"].(bool); ok && inStock {
		query = query.Where("stock > 0")
	}

	if rating, ok := filters["rating"].(float64); ok {
		query = query.Where("rating >= ?", rating)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	if sort, ok := filters["sort"].(string); ok {
		switch sort {
		case "newest":
			query = query.Order("created_at DESC")
		case "oldest":
			query = query.Order("created_at ASC")
		case "price-asc":
			query = query.Order("price ASC")
		case "price-desc":
			query = query.Order("price DESC")
		case "name-asc":
			query = query.Order("name ASC")
		case "name-desc":
			query = query.Order("name DESC")
		case "rating-desc":
			query = query.Order("rating DESC")
		case "popular":
			query = query.Order("sales DESC, views DESC")
		default:
			query = query.Order("created_at DESC")
		}
	} else {
		query = query.Order("created_at DESC")
	}

	// Apply pagination
	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&products).Error

	return products, total, err
}

// GetFeatured gets featured products
func (r *ProductRepository) GetFeatured(limit int) ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("Category").Preload("Seller").
		Order("rating DESC, sales DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// GetNewArrivals gets new arrival products
func (r *ProductRepository) GetNewArrivals(limit int) ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("Category").Preload("Seller").
		Order("created_at DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// GetBestsellers gets bestseller products
func (r *ProductRepository) GetBestsellers(limit int) ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("Category").Preload("Seller").
		Order("sales DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// Update updates a product
func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

// Delete deletes a product
func (r *ProductRepository) Delete(id string) error {
	return r.db.Delete(&models.Product{}, "id = ?", id).Error
}

// GetBySellerID gets products by seller ID
func (r *ProductRepository) GetBySellerID(sellerID string, page, limit int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Where("seller_id = ?", sellerID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error

	return products, total, err
}

// IncrementViews increments product views
func (r *ProductRepository) IncrementViews(id string) error {
	return r.db.Model(&models.Product{}).Where("id = ?", id).UpdateColumn("views", gorm.Expr("views + ?", 1)).Error
}
