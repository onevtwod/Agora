package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// SetupGinTestMode sets Gin to test mode
func SetupGinTestMode() {
	gin.SetMode(gin.TestMode)
}

// CreateTestContext creates a test Gin context
func CreateTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return c, w
}

// CreateTestRequest creates a test HTTP request
func CreateTestRequest(method, url string, body interface{}) *http.Request {
	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req, _ := http.NewRequest(method, url, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// AssertSuccessResponse asserts a successful API response
func AssertSuccessResponse(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int) {
	assert.Equal(t, expectedStatus, w.Code)

	var response utils.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success, "Response should be successful")
}

// AssertErrorResponse asserts an error API response
func AssertErrorResponse(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int, expectedCode string) {
	assert.Equal(t, expectedStatus, w.Code)

	var response utils.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.False(t, response.Success, "Response should indicate error")
	if expectedCode != "" {
		assert.Equal(t, expectedCode, response.Error.Code)
	}
}

// AssertPaginatedResponse asserts a paginated API response
func AssertPaginatedResponse(t assert.TestingT, w *httptest.ResponseRecorder) {
	assert.Equal(t, http.StatusOK, w.Code)

	var response utils.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.NotNil(t, response.Meta)
	assert.NotNil(t, response.Meta.Pagination)
}

// SetAuthContext sets authentication context for testing
func SetAuthContext(c *gin.Context, userID string, role string) {
	c.Set("userID", userID)
	c.Set("role", role)
}

// MockRequestID sets a mock request ID in context
func MockRequestID(c *gin.Context, requestID string) {
	c.Set("requestID", requestID)
	c.Request.Header.Set("X-Request-ID", requestID)
}
