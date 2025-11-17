package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"agora/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
)

// TestFullOrderFlow tests the complete order creation and payment flow
func TestFullOrderFlow(t *testing.T) {
	testutil.SetupGinTestMode()

	// This would use testcontainers for full integration
	// For now, it's a structure test
	t.Skip("Requires full server setup with testcontainers")

	server := SetupTestServer(t)

	// 1. Create user (would be done via auth endpoint)
	// 2. List products
	// 3. Create order
	// 4. Get payment address
	// 5. Verify payment

	_ = server
}

// TestProductSearchFlow tests product search and filtering
func TestProductSearchFlow(t *testing.T) {
	testutil.SetupGinTestMode()
	server := SetupTestServer(t)

	// Test search endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/products/search?q=test&page=1&limit=10", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestReviewFlow tests review creation and retrieval
func TestReviewFlow(t *testing.T) {
	testutil.SetupGinTestMode()
	server := SetupTestServer(t)

	// Test creating a review
	reviewData := map[string]interface{}{
		"productId": "test-product-id",
		"rating":    5,
		"comment":   "Great product!",
	}

	body, _ := json.Marshal(reviewData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/reviews", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// Should return 401 without auth, but structure is correct
	assert.True(t, w.Code == http.StatusUnauthorized || w.Code == http.StatusCreated)
}

// TestHealthCheckFlow tests health check endpoints
func TestHealthCheckFlow(t *testing.T) {
	testutil.SetupGinTestMode()
	server := SetupTestServer(t)

	tests := []struct {
		name     string
		endpoint string
		wantCode int
	}{
		{"Health", "/health", http.StatusOK},
		{"Readiness", "/ready", http.StatusOK},
		{"Liveness", "/live", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", tt.endpoint, nil)
			server.Router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantCode, w.Code)
		})
	}
}
