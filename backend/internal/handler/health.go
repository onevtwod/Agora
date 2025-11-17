package handler

import (
	"context"
	"net/http"
	"time"

	"agora/backend/internal/database"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health check requests
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthCheck handles GET /health
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	health := gin.H{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"services":  h.checkServices(),
	}

	// Check if all services are healthy
	allHealthy := true
	services := health["services"].(gin.H)
	for _, status := range services {
		if status != "ok" {
			allHealthy = false
			break
		}
	}

	if !allHealthy {
		c.JSON(http.StatusServiceUnavailable, health)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, health)
}

// checkServices checks the health of all services
func (h *HealthHandler) checkServices() gin.H {
	services := gin.H{
		"database": h.checkDatabase(),
	}

	return services
}

// checkDatabase checks database connectivity
func (h *HealthHandler) checkDatabase() string {
	sqlDB, err := database.GetSQLDB()
	if err != nil {
		return "error"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return "error"
	}

	// Check connection stats
	stats := sqlDB.Stats()
	if stats.OpenConnections == 0 {
		return "warning"
	}

	return "ok"
}

// ReadinessCheck handles GET /ready
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	// Check if database is ready
	sqlDB, err := database.GetSQLDB()
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Database not available", "NOT_READY")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Database not ready", "NOT_READY")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "ready"})
}

// LivenessCheck handles GET /live
func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	// Simple liveness check - just verify the service is running
	utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "alive"})
}
