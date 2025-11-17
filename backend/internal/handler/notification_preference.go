package handler

import (
	"net/http"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// NotificationPreferenceHandler handles notification preference HTTP requests
type NotificationPreferenceHandler struct {
	prefRepo *repository.NotificationPreferenceRepository
}

// NewNotificationPreferenceHandler creates a new notification preference handler
func NewNotificationPreferenceHandler() *NotificationPreferenceHandler {
	return &NotificationPreferenceHandler{
		prefRepo: repository.NewNotificationPreferenceRepository(),
	}
}

// GetPreferences handles GET /api/v1/notification-preferences
func (h *NotificationPreferenceHandler) GetPreferences(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	preferences, err := h.prefRepo.GetPreferences(userIDStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch preferences", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, preferences)
}

// UpdatePreferences handles PUT /api/v1/notification-preferences
func (h *NotificationPreferenceHandler) UpdatePreferences(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	var req struct {
		Channel   string `json:"channel" binding:"required"`
		EventType string `json:"eventType" binding:"required"`
		Enabled   bool   `json:"enabled" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	preference := &models.NotificationPreference{
		UserID:    userIDStr,
		Channel:   models.NotificationChannel(req.Channel),
		EventType: models.NotificationType(req.EventType),
		Enabled:   req.Enabled,
	}

	if err := h.prefRepo.UpdatePreference(preference); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update preference", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, preference)
}

// SetDefaults handles POST /api/v1/notification-preferences/defaults
func (h *NotificationPreferenceHandler) SetDefaults(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	if err := h.prefRepo.SetDefaults(userIDStr); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to set default preferences", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Default preferences set"})
}

