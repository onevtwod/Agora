package middleware

import (
	"strconv"
	"time"

	"agora/backend/internal/metrics"

	"github.com/gin-gonic/gin"
)

// MetricsMiddleware tracks HTTP metrics
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()

		// Get endpoint (simplified path)
		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = c.Request.URL.Path
		}

		// Record metrics
		status := strconv.Itoa(c.Writer.Status())
		metrics.HTTPRequestDuration.WithLabelValues(
			c.Request.Method,
			endpoint,
			status,
		).Observe(duration)

		metrics.HTTPRequestTotal.WithLabelValues(
			c.Request.Method,
			endpoint,
			status,
		).Inc()
	}
}
