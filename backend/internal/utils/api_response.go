package utils

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// APIResponse represents a standardized API response with metadata
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *APIError   `json:"error,omitempty"`
	Meta      *Meta       `json:"meta,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// APIError represents a standardized error response
type APIError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// Meta represents response metadata
type Meta struct {
	Pagination *Pagination `json:"pagination,omitempty"`
	RequestID  string      `json:"requestId,omitempty"`
	Version    string      `json:"version,omitempty"`
}

// SuccessResponseNew sends a successful JSON response with metadata
func SuccessResponseNew(c *gin.Context, statusCode int, data interface{}) {
	response := APIResponse{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Meta: &Meta{
			RequestID: getRequestID(c),
			Version:   "v1",
		},
	}

	// Set proper headers
	c.Header("Content-Type", "application/json")
	c.Header("X-API-Version", "v1")

	c.JSON(statusCode, response)
}

// ErrorResponseNew sends an error JSON response
func ErrorResponseNew(c *gin.Context, statusCode int, message, code string) {
	response := APIResponse{
		Success:   false,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Error: &APIError{
			Code:    code,
			Message: message,
		},
		Meta: &Meta{
			RequestID: getRequestID(c),
			Version:   "v1",
		},
	}

	// Set proper headers
	c.Header("Content-Type", "application/json")
	c.Header("X-API-Version", "v1")

	c.JSON(statusCode, response)
}

// ErrorResponseWithDetails sends an error response with additional details
func ErrorResponseWithDetails(c *gin.Context, statusCode int, message, code string, details map[string]string) {
	response := APIResponse{
		Success:   false,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		Meta: &Meta{
			RequestID: getRequestID(c),
			Version:   "v1",
		},
	}

	c.Header("Content-Type", "application/json")
	c.Header("X-API-Version", "v1")

	c.JSON(statusCode, response)
}

// PaginatedResponseNew sends a paginated JSON response
func PaginatedResponseNew(c *gin.Context, data interface{}, pagination *Pagination) {
	response := APIResponse{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Meta: &Meta{
			Pagination: pagination,
			RequestID:  getRequestID(c),
			Version:    "v1",
		},
	}

	c.Header("Content-Type", "application/json")
	c.Header("X-API-Version", "v1")
	c.Header("X-Total-Count", strconv.Itoa(pagination.Total))
	c.Header("X-Page", strconv.Itoa(pagination.Page))
	c.Header("X-Per-Page", strconv.Itoa(pagination.Limit))

	c.JSON(http.StatusOK, response)
}

// CreatedResponse sends a 201 Created response
func CreatedResponse(c *gin.Context, data interface{}, location string) {
	response := APIResponse{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Meta: &Meta{
			RequestID: getRequestID(c),
			Version:   "v1",
		},
	}

	c.Header("Content-Type", "application/json")
	c.Header("Location", location)
	c.Header("X-API-Version", "v1")

	c.JSON(http.StatusCreated, response)
}

// NoContentResponse sends a 204 No Content response
func NoContentResponse(c *gin.Context) {
	c.Header("X-API-Version", "v1")
	c.Status(http.StatusNoContent)
}

// getRequestID retrieves request ID from context
func getRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("requestID"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}
