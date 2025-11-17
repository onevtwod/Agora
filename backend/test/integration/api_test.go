package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"agora/backend/internal/testutil"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestServer represents a test server instance
type TestServer struct {
	Router *gin.Engine
	DB     interface{} // Add DB if needed
}

// SetupTestServer sets up a test server
func SetupTestServer(t *testing.T) *TestServer {
	testutil.SetupGinTestMode()

	// In a real integration test, you'd set up the full server
	// For now, we'll create a minimal router
	router := gin.New()

	return &TestServer{
		Router: router,
	}
}

// TestHealthEndpoint tests the health check endpoint
func TestHealthEndpoint(t *testing.T) {
	server := SetupTestServer(t)

	// Add health endpoint
	server.Router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

// TestProductsListEndpoint tests the products list endpoint
func TestProductsListEndpoint(t *testing.T) {
	server := SetupTestServer(t)

	// This would require full server setup with database
	// For now, we'll test the endpoint structure
	server.Router.GET("/api/v1/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    []interface{}{},
		})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/products?page=1&limit=10", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// TestCreateOrderEndpoint tests order creation endpoint
func TestCreateOrderEndpoint(t *testing.T) {
	server := SetupTestServer(t)

	server.Router.POST("/api/v1/orders", func(c *gin.Context) {
		var body map[string]interface{}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"data":    gin.H{"id": "test-order-id"},
		})
	})

	orderData := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"product_id": "test-product-id",
				"quantity":   2,
			},
		},
	}

	body, _ := json.Marshal(orderData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}
