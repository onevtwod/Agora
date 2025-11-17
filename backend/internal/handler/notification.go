package handler

import (
	"net/http"
	"strconv"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// NotificationHandler handles notification-related HTTP requests
type NotificationHandler struct {
	notifRepo *repository.NotificationRepository
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler() *NotificationHandler {
	return &NotificationHandler{
		notifRepo: repository.NewNotificationRepository(),
	}
}

// ListNotifications handles GET /api/v1/notifications
func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	unreadOnly := c.Query("unread") == "true"

	var notifications []interface{}
	var total int64
	var err error

	if unreadOnly {
		var notifs []models.Notification
		notifs, total, err = h.notifRepo.GetUnreadByUserID(userIDStr, page, limit)
		if err == nil {
			notifications = make([]interface{}, len(notifs))
			for i := range notifs {
				notifications[i] = notifs[i]
			}
		}
	} else {
		var notifs []models.Notification
		notifs, total, err = h.notifRepo.GetByUserID(userIDStr, page, limit)
		if err == nil {
			notifications = make([]interface{}, len(notifs))
			for i := range notifs {
				notifications[i] = notifs[i]
			}
		}
	}

	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch notifications", "INTERNAL_ERROR")
		return
	}

	pagination := &utils.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      int(total),
		TotalPages: utils.CalculateTotalPages(int(total), limit),
	}

	utils.PaginatedResponse(c, notifications, pagination)
}

// GetNotification handles GET /api/v1/notifications/:id
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	notification, err := h.notifRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Notification not found", "NOT_FOUND")
		return
	}

	// Verify ownership
	if notification.UserID != userIDStr {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, notification)
}

// MarkAsRead handles PUT /api/v1/notifications/:id/read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	notification, err := h.notifRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Notification not found", "NOT_FOUND")
		return
	}

	// Verify ownership
	if notification.UserID != userIDStr {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := h.notifRepo.MarkAsRead(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to mark notification as read", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// MarkAllAsRead handles PUT /api/v1/notifications/read-all
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	if err := h.notifRepo.MarkAllAsRead(userIDStr); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to mark all notifications as read", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"message": "All notifications marked as read"})
}

// DeleteNotification handles DELETE /api/v1/notifications/:id
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	notification, err := h.notifRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Notification not found", "NOT_FOUND")
		return
	}

	// Verify ownership
	if notification.UserID != userIDStr {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := h.notifRepo.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete notification", "INTERNAL_ERROR")
		return
	}

	c.Status(http.StatusNoContent)
}

// GetUnreadCount handles GET /api/v1/notifications/unread-count
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	count, err := h.notifRepo.GetUnreadCount(userIDStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get unread count", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{"count": count})
}

