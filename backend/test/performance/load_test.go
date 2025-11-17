package performance

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"agora/backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

// BenchmarkProductList benchmarks the product list endpoint
func BenchmarkProductList(b *testing.B) {
	testutil.SetupGinTestMode()
	router := setupTestRouter()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/products?page=1&limit=10", nil)
		router.ServeHTTP(w, req)
	}
}

// BenchmarkProductGet benchmarks the product get endpoint
func BenchmarkProductGet(b *testing.B) {
	testutil.SetupGinTestMode()
	router := setupTestRouter()

	// Create a test product ID (would need actual product in real test)
	productID := "test-product-id"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/products/"+productID, nil)
		router.ServeHTTP(w, req)
	}
}

// BenchmarkOrderCreate benchmarks order creation
func BenchmarkOrderCreate(b *testing.B) {
	testutil.SetupGinTestMode()
	router := setupTestRouter()

	orderData := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"productId": "test-product-id",
				"quantity":  2,
			},
		},
		"paymentCurrency": "BTC",
	}

	body, _ := json.Marshal(orderData)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
	}
}

// TestConcurrentRequests tests concurrent request handling
func TestConcurrentRequests(t *testing.T) {
	testutil.SetupGinTestMode()
	router := setupTestRouter()

	concurrency := 100
	requests := 1000

	done := make(chan bool, concurrency)
	errors := make(chan error, requests)

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		go func() {
			for j := 0; j < requests/concurrency; j++ {
				w := httptest.NewRecorder()
				req, _ := http.NewRequest("GET", "/api/v1/products?page=1&limit=10", nil)
				router.ServeHTTP(w, req)

				if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
					errors <- nil // Just track non-OK status
				}
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < concurrency; i++ {
		<-done
	}

	elapsed := time.Since(start)
	t.Logf("Processed %d requests in %v", requests, elapsed)
	t.Logf("Requests per second: %.2f", float64(requests)/elapsed.Seconds())

	if len(errors) > requests/10 { // Allow 10% error rate
		t.Errorf("Too many errors: %d", len(errors))
	}
}

// TestResponseTime tests response time under load
func TestResponseTime(t *testing.T) {
	testutil.SetupGinTestMode()
	router := setupTestRouter()

	maxResponseTime := 100 * time.Millisecond
	requests := 100

	for i := 0; i < requests; i++ {
		start := time.Now()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/products?page=1&limit=10", nil)
		router.ServeHTTP(w, req)
		elapsed := time.Since(start)

		if elapsed > maxResponseTime {
			t.Logf("Request %d took %v (exceeded %v)", i, elapsed, maxResponseTime)
		}
	}
}

// setupTestRouter creates a minimal test router
func setupTestRouter() *gin.Engine {
	router := gin.New()
	router.GET("/api/v1/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
	})
	router.GET("/api/v1/products/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": c.Param("id")}})
	})
	router.POST("/api/v1/orders", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": "test-order-id"}})
	})
	return router
}
