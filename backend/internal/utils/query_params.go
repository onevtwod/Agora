package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetPaginationParams extracts and validates pagination parameters
func GetPaginationParams(c *gin.Context) (page, limit int) {
	pageVal, pageExists := c.Get("page")
	limitVal, limitExists := c.Get("limit")

	if pageExists {
		if pageInt, ok := pageVal.(int); ok {
			page = pageInt
		} else {
			page = 1
		}
	} else {
		page = 1
	}

	if limitExists {
		if limitInt, ok := limitVal.(int); ok {
			limit = limitInt
		} else {
			limit = 12
		}
	} else {
		limit = 12
	}

	return page, limit
}

// GetIntQuery gets an integer query parameter with default value
func GetIntQuery(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.DefaultQuery(key, strconv.Itoa(defaultValue))
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// GetFloatQuery gets a float query parameter with default value
func GetFloatQuery(c *gin.Context, key string, defaultValue float64) float64 {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

// GetBoolQuery gets a boolean query parameter
func GetBoolQuery(c *gin.Context, key string) bool {
	value := c.Query(key)
	return value == "true" || value == "1"
}

// GetStringQuery gets a string query parameter with default
func GetStringQuery(c *gin.Context, key, defaultValue string) string {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	return value
}

