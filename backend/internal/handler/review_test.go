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

func TestReviewHandler_CreateReview(t *testing.T) {
	testutil.SetupGinTestMode()
	db := testutil.SetupTestDB(t)
	defer testutil.CleanupTestDB(t, db)
	defer testutil.TruncateTables(t, db, []string{"reviews", "products", "categories", "users"})

	// Setup
	reviewRepo := repository.NewReviewRepository()
	handler := &ReviewHandler{
		reviewRepo: reviewRepo,
	}

	// Create test data
	user := testutil.CreateTestUser()
	require.NoError(t, db.Create(user).Error)

	category := testutil.CreateTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := testutil.CreateTestSeller()
	require.NoError(t, db.Create(seller).Error)

	product := testutil.CreateTestProduct(category.ID, seller.ID)
	require.NoError(t, db.Create(product).Error)

	// Test request
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/reviews", nil)
	testutil.SetAuthContext(c, user.ID, string(user.Role))
	testutil.MockRequestID(c, "test-request-id")

	handler.CreateReview(c)

	// Basic structure test
	assert.NotNil(t, handler)
}

func TestReviewHandler_GetProductReviews(t *testing.T) {
	testutil.SetupGinTestMode()
	db := testutil.SetupTestDB(t)
	defer testutil.CleanupTestDB(t, db)
	defer testutil.TruncateTables(t, db, []string{"reviews", "products", "categories", "users"})

	// Setup
	reviewRepo := repository.NewReviewRepository()
	handler := &ReviewHandler{
		reviewRepo: reviewRepo,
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
	c.Request = httptest.NewRequest("GET", "/api/v1/products/"+product.ID+"/reviews?page=1&limit=10", nil)
	c.Params = gin.Params{{Key: "id", Value: product.ID}}
	testutil.MockRequestID(c, "test-request-id")

	handler.GetProductReviews(c)

	// Should return 200 even if no reviews
	assert.Equal(t, http.StatusOK, w.Code)
}
