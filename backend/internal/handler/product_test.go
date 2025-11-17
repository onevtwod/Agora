package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"agora/backend/internal/repository"
	"agora/backend/internal/testutil"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProductHandler_ListProducts(t *testing.T) {
	testutil.SetupGinTestMode()
	db := testutil.SetupTestDB(t)
	defer testutil.CleanupTestDB(t, db)
	defer testutil.TruncateTables(t, db, []string{"products", "categories", "users"})

	// Setup
	productRepo := repository.NewProductRepositoryWithDB(db)
	mockExchange := testutil.NewMockExchangeService()
	handler := &ProductHandler{
		productRepo:     productRepo,
		exchangeService: mockExchange,
	}

	// Create test data
	category := testutil.CreateTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := testutil.CreateTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := testutil.CreateTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Test request
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/products?page=1&limit=10", nil)
	testutil.MockRequestID(c, "test-request-id")

	handler.ListProducts(c)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	testutil.AssertPaginatedResponse(t, w)
}

func TestProductHandler_GetProduct(t *testing.T) {
	testutil.SetupGinTestMode()
	db := testutil.SetupTestDB(t)
	defer testutil.CleanupTestDB(t, db)
	defer testutil.TruncateTables(t, db, []string{"products", "categories", "users"})

	// Setup
	productRepo := repository.NewProductRepositoryWithDB(db)
	mockExchange := testutil.NewMockExchangeService()
	handler := &ProductHandler{
		productRepo:     productRepo,
		exchangeService: mockExchange,
	}

	// Create test data
	category := testutil.CreateTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := testutil.CreateTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := testutil.CreateTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Test request
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/products/"+product.ID, nil)
	c.Params = gin.Params{{Key: "id", Value: product.ID}}
	testutil.MockRequestID(c, "test-request-id")

	handler.GetProduct(c)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)
	testutil.AssertSuccessResponse(t, w, http.StatusOK)
}

func TestProductHandler_GetProduct_NotFound(t *testing.T) {
	testutil.SetupGinTestMode()
	db := testutil.SetupTestDB(t)
	defer testutil.CleanupTestDB(t, db)

	// Setup
	productRepo := repository.NewProductRepositoryWithDB(db)
	mockExchange := testutil.NewMockExchangeService()
	handler := &ProductHandler{
		productRepo:     productRepo,
		exchangeService: mockExchange,
	}

	// Test request with non-existent ID
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/products/00000000-0000-0000-0000-000000000000", nil)
	c.Params = gin.Params{{Key: "id", Value: "00000000-0000-0000-0000-000000000000"}}
	testutil.MockRequestID(c, "test-request-id")

	handler.GetProduct(c)

	// Assertions
	assert.Equal(t, http.StatusNotFound, w.Code)
	testutil.AssertErrorResponse(t, w, http.StatusNotFound, "NOT_FOUND")
}
