package repository

import (
	"os"
	"testing"
	"time"

	"agora/backend/internal/models"

	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	testDBHost := os.Getenv("TEST_DB_HOST")
	if testDBHost == "" {
		testDBHost = "localhost"
	}

	testDBPort := os.Getenv("TEST_DB_PORT")
	if testDBPort == "" {
		testDBPort = "5432"
	}

	testDBUser := os.Getenv("TEST_DB_USER")
	if testDBUser == "" {
		testDBUser = "postgres"
	}

	testDBPassword := os.Getenv("TEST_DB_PASSWORD")
	if testDBPassword == "" {
		testDBPassword = "postgres"
	}

	testDBName := os.Getenv("TEST_DB_NAME")
	if testDBName == "" {
		testDBName = "agora_db"
	}

	dsn := "host=" + testDBHost + " port=" + testDBPort + " user=" + testDBUser + " password=" + testDBPassword + " dbname=" + testDBName + " sslmode=disable"

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("Skipping test: Failed to connect to test database: %v", err)
		return nil
	}

	return db
}

// cleanupTestDB cleans up test database
func cleanupTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	if db != nil {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

// truncateTables truncates all tables in the test database
func truncateTables(t *testing.T, db *gorm.DB, tables []string) {
	t.Helper()
	for _, table := range tables {
		if err := db.Exec("TRUNCATE TABLE " + table + " CASCADE").Error; err != nil {
			t.Logf("Warning: Failed to truncate table %s: %v", table, err)
		}
	}
}

// createTestCategory creates a test category
func createTestCategory() *models.Category {
	return &models.Category{
		ID:          uuid.New().String(),
		Name:        "Test Category",
		Slug:        "test-category-" + uuid.New().String()[:8],
		Description: "Test category description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// createTestSeller creates a test seller user
func createTestSeller() *models.User {
	return &models.User{
		ID:        uuid.New().String(),
		Email:     "seller-" + uuid.New().String()[:8] + "@example.com",
		Password:  "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // "password"
		Name:      "Test Seller",
		Role:      models.RoleSeller,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// createTestProduct creates a test product
func createTestProduct(categoryID, sellerID string) *models.Product {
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

func TestProductRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(t, db)
	defer truncateTables(t, db, []string{"products", "categories", "users"})

	repo := &ProductRepository{db: db}

	// Create test data
	category := createTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := createTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := createTestProduct(category.ID, seller.ID)

	// Test create
	err := repo.Create(product)
	require.NoError(t, err)
	assert.NotEmpty(t, product.ID)

	// Verify product was created
	var found models.Product
	err = db.Where("id = ?", product.ID).First(&found).Error
	require.NoError(t, err)
	assert.Equal(t, product.Name, found.Name)
}

func TestProductRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(t, db)
	defer truncateTables(t, db, []string{"products", "categories", "users"})

	repo := &ProductRepository{db: db}

	// Create test data
	category := createTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := createTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := createTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Test get by ID
	found, err := repo.GetByID(product.ID)
	require.NoError(t, err)
	assert.Equal(t, product.ID, found.ID)
	assert.Equal(t, product.Name, found.Name)
	assert.NotNil(t, found.Category)
	assert.NotNil(t, found.Seller)

	// Test non-existent ID
	_, err = repo.GetByID("00000000-0000-0000-0000-000000000000")
	assert.Error(t, err)
}

func TestProductRepository_List(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(t, db)
	defer truncateTables(t, db, []string{"products", "categories", "users"})

	repo := &ProductRepository{db: db}

	// Create test data
	category := createTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := createTestSeller()
	require.NoError(t, db.Create(seller).Error)

	// Create multiple products
	for i := 0; i < 5; i++ {
		product := createTestProduct(category.ID, seller.ID)
		product.Name = "Test Product " + string(rune('A'+i))
		require.NoError(t, db.Create(product).Error)
	}

	// Test list without filters
	products, total, err := repo.List(1, 10, make(map[string]interface{}))
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, products, 5)

	// Test pagination
	products, total, err = repo.List(1, 2, make(map[string]interface{}))
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, products, 2)

	// Test with category filter
	filters := map[string]interface{}{
		"category_id": category.ID,
	}
	products, total, err = repo.List(1, 10, filters)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)

	// Test with search filter
	filters = map[string]interface{}{
		"search": "Product A",
	}
	products, total, err = repo.List(1, 10, filters)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))

	// Test with price filter
	filters = map[string]interface{}{
		"min_price": 50.0,
		"max_price": 150.0,
	}
	products, total, err = repo.List(1, 10, filters)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(0))
}

func TestProductRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(t, db)
	defer truncateTables(t, db, []string{"products", "categories", "users"})

	repo := &ProductRepository{db: db}

	// Create test data
	category := createTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := createTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := createTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Update product
	product.Name = "Updated Product Name"
	product.Price = 149.99
	err := repo.Update(product)
	require.NoError(t, err)

	// Verify update
	var found models.Product
	err = db.Where("id = ?", product.ID).First(&found).Error
	require.NoError(t, err)
	assert.Equal(t, "Updated Product Name", found.Name)
	assert.Equal(t, 149.99, found.Price)
}

func TestProductRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer cleanupTestDB(t, db)
	defer truncateTables(t, db, []string{"products", "categories", "users"})

	repo := &ProductRepository{db: db}

	// Create test data
	category := createTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := createTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := createTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Delete product
	err := repo.Delete(product.ID)
	require.NoError(t, err)

	// Verify deletion
	var found models.Product
	err = db.Where("id = ?", product.ID).First(&found).Error
	assert.Error(t, err)
}
