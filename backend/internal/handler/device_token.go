package handler

import (
	"net/http"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// DeviceTokenHandler handles device token HTTP requests
type DeviceTokenHandler struct {
	deviceRepo *repository.DeviceTokenRepository
}

// NewDeviceTokenHandler creates a new device token handler
func NewDeviceTokenHandler() *DeviceTokenHandler {
	return &DeviceTokenHandler{
		deviceRepo: repository.NewDeviceTokenRepository(),
	}
}

// RegisterDeviceToken handles POST /api/v1/device-tokens
func (h *DeviceTokenHandler) RegisterDeviceToken(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	var req struct {
		Token    string `json:"token" binding:"required"`
		Platform string `json:"platform" binding:"required,oneof=ios android"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	deviceToken := &models.DeviceToken{
		UserID:   userIDStr,
		Token:    req.Token,
		Platform: models.DevicePlatform(req.Platform),
	}

	if err := h.deviceRepo.Create(deviceToken); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to register device token", "INTERNAL_ERROR")
		return
	}

	utils.CreatedResponse(c, deviceToken, "")
}

// DeleteDeviceToken handles DELETE /api/v1/device-tokens/:id
func (h *DeviceTokenHandler) DeleteDeviceToken(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	deviceToken, err := h.deviceRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Device token not found", "NOT_FOUND")
		return
	}

	// Verify ownership
	if deviceToken.UserID != userIDStr {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := h.deviceRepo.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete device token", "INTERNAL_ERROR")
		return
	}

	c.Status(http.StatusNoContent)
}

