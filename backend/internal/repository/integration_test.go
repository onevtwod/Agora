package repository_test

import (
	"testing"

	"agora/backend/internal/repository"
	"agora/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProductRepository_Integration tests product repository with testcontainers
func TestProductRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, cleanup := testutil.SetupTestContainerDB(t)
	defer cleanup()
	defer testutil.TruncateTables(t, db, []string{"products", "categories", "users"})

	repo := repository.NewProductRepositoryWithDB(db)

	// Create test data
	category := testutil.CreateTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := testutil.CreateTestSeller()
	require.NoError(t, db.Create(seller).Error)

	// Test create
	product := testutil.CreateTestProduct(category.ID, seller.ID)
	err := repo.Create(product)
	require.NoError(t, err)
	assert.NotEmpty(t, product.ID)

	// Test get
	found, err := repo.GetByID(product.ID)
	require.NoError(t, err)
	assert.Equal(t, product.Name, found.Name)

	// Test list
	products, total, err := repo.List(1, 10, make(map[string]interface{}))
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, products, 1)

	// Test update
	product.Name = "Updated Product"
	err = repo.Update(product)
	require.NoError(t, err)

	// Verify update
	updated, err := repo.GetByID(product.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Product", updated.Name)

	// Test delete
	err = repo.Delete(product.ID)
	require.NoError(t, err)

	// Verify deletion
	_, err = repo.GetByID(product.ID)
	assert.Error(t, err)
}

// TestProductRepository_ConcurrentAccess tests concurrent access to repository
func TestProductRepository_ConcurrentAccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, cleanup := testutil.SetupTestContainerDB(t)
	defer cleanup()
	defer testutil.TruncateTables(t, db, []string{"products", "categories", "users"})

	repo := repository.NewProductRepositoryWithDB(db)

	// Create test data
	category := testutil.CreateTestCategory()
	require.NoError(t, db.Create(category).Error)

	seller := testutil.CreateTestSeller()
	require.NoError(t, db.Create(seller).Error)

	// Create products concurrently
	concurrency := 10
	done := make(chan bool, concurrency)
	errors := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id int) {
			product := testutil.CreateTestProduct(category.ID, seller.ID)
			product.Name = "Product " + string(rune('A'+id))
			err := repo.Create(product)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < concurrency; i++ {
		<-done
	}

	// Verify all products were created
	products, total, err := repo.List(1, 100, make(map[string]interface{}))
	require.NoError(t, err)
	assert.Equal(t, int64(concurrency), total)
	assert.Len(t, products, concurrency)

	if len(errors) > 0 {
		t.Errorf("Errors during concurrent creation: %d", len(errors))
	}
}
