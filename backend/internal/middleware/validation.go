package middleware

import (
	"net/http"
	"strconv"

	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ValidatePagination validates pagination query parameters
func ValidatePagination() gin.HandlerFunc {
	return func(c *gin.Context) {
		pageStr := c.DefaultQuery("page", "1")
		limitStr := c.DefaultQuery("limit", "12")

		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid page parameter. Must be a positive integer.", "INVALID_PAGE")
			c.Abort()
			return
		}

		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid limit parameter. Must be between 1 and 100.", "INVALID_LIMIT")
			c.Abort()
			return
		}

		// Store validated values in context
		c.Set("page", page)
		c.Set("limit", limit)

		c.Next()
	}
}

// ValidateUUID validates UUID path parameters
func ValidateUUID(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param(paramName)
		if id == "" {
			utils.ErrorResponse(c, http.StatusBadRequest, "ID parameter is required", "MISSING_ID")
			c.Abort()
			return
		}

		// Basic UUID validation (36 characters with dashes)
		if len(id) != 36 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID format", "INVALID_ID")
			c.Abort()
			return
		}

		c.Next()
	}
}
