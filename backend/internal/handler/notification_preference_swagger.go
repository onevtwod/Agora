package handler

// This file contains Swagger annotations for notification preference endpoints

// @Summary      Get notification preferences
// @Description  Get all notification preferences for the authenticated user
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Router       /notification-preferences [get]
func _() {}

// @Summary      Update notification preference
// @Description  Update a specific notification preference for the authenticated user
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        preference  body      object  true  "Preference update request"
// @Success      200         {object}  object
// @Failure      400         {object}  object
// @Failure      401         {object}  object
// @Router       /notification-preferences [put]
func _() {}

// @Summary      Set default preferences
// @Description  Set default notification preferences (all enabled) for the authenticated user
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Router       /notification-preferences/defaults [post]
func _() {}

