package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ErrorHandler is a middleware that handles errors
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			switch err.Err {
			case gorm.ErrRecordNotFound:
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Resource not found",
					"code":  "NOT_FOUND",
				})
			default:
				log.Printf("Error: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
					"code":  "INTERNAL_ERROR",
				})
			}
			c.Abort()
		}
	}
}

