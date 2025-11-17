package handler

// This file contains Swagger annotations for notification endpoints

// @Summary      List notifications
// @Description  Get a paginated list of notifications for the authenticated user
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page    query     int     false  "Page number" default(1)
// @Param        limit   query     int     false  "Items per page" default(20)
// @Param        unread  query     bool    false  "Filter unread notifications"
// @Success      200     {object}  object
// @Failure      401     {object}  object
// @Router       /notifications [get]
func _() {}

// @Summary      Get notification
// @Description  Get detailed information about a specific notification
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Notification ID"
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /notifications/{id} [get]
func _() {}

// @Summary      Mark notification as read
// @Description  Mark a specific notification as read
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Notification ID"
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /notifications/{id}/read [put]
func _() {}

// @Summary      Mark all notifications as read
// @Description  Mark all notifications for the authenticated user as read
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Router       /notifications/read-all [put]
func _() {}

// @Summary      Delete notification
// @Description  Delete a specific notification
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Notification ID"
// @Success      204  "No Content"
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /notifications/{id} [delete]
func _() {}

// @Summary      Get unread count
// @Description  Get the count of unread notifications for the authenticated user
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Router       /notifications/unread-count [get]
func _() {}

