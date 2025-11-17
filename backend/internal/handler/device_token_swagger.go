package handler

// This file contains Swagger annotations for device token endpoints

// @Summary      Register device token
// @Description  Register a device token for push notifications
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        device  body      object  true  "Device token registration request"
// @Success      201     {object}  object
// @Failure      400     {object}  object
// @Failure      401     {object}  object
// @Router       /device-tokens [post]
func _() {}

// @Summary      Delete device token
// @Description  Unregister a device token
// @Tags         Notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Device token ID"
// @Success      204  "No Content"
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /device-tokens/{id} [delete]
func _() {}

