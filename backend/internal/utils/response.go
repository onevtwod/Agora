package utils

import (
	"github.com/gin-gonic/gin"
)

// Response represents a standard API response (legacy, use APIResponse from api_response.go)
type Response struct {
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
	Code       string      `json:"code,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Pagination represents pagination metadata
type Pagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// SuccessResponse sends a successful JSON response (uses new APIResponse format)
// This function is now a wrapper that calls the new APIResponse format
func SuccessResponse(c *gin.Context, statusCode int, data interface{}) {
	SuccessResponseNew(c, statusCode, data)
}

// ErrorResponse sends an error JSON response (uses new APIResponse format)
// This function is now a wrapper that calls the new APIResponse format
func ErrorResponse(c *gin.Context, statusCode int, errorMsg, errorCode string) {
	ErrorResponseNew(c, statusCode, errorMsg, errorCode)
}

// PaginatedResponse sends a paginated JSON response (uses new APIResponse format)
// This function is now a wrapper that calls the new APIResponse format
func PaginatedResponse(c *gin.Context, data interface{}, pagination *Pagination) {
	PaginatedResponseNew(c, data, pagination)
}

// CalculateTotalPages calculates total pages from total items and limit
func CalculateTotalPages(total, limit int) int {
	if limit <= 0 {
		return 0
	}
	pages := total / limit
	if total%limit > 0 {
		pages++
	}
	return pages
}

