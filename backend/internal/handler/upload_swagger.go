package handler

// This file contains Swagger annotations for upload endpoints

// @Summary      Upload image
// @Description  Upload a single image file
// @Tags         Upload
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        file  formData  file  true  "Image file (max 5MB)"
// @Success      201   {object}  object
// @Failure      400   {object}  object
// @Failure      401   {object}  object
// @Failure      500   {object}  object
// @Router       /upload/image [post]
func _() {}

// @Summary      Upload multiple images
// @Description  Upload multiple image files at once
// @Tags         Upload
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        files formData  file  true  "Image files (max 5MB each)"
// @Success      201   {object}  object
// @Failure      400   {object}  object
// @Failure      401   {object}  object
// @Failure      500   {object}  object
// @Router       /upload/images [post]
func _() {}

// @Summary      Delete image
// @Description  Delete an uploaded image by URL
// @Tags         Upload
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        url   query     string  true  "Image URL to delete"
// @Success      204   "No Content"
// @Failure      400   {object}  object
// @Failure      401   {object}  object
// @Failure      500   {object}  object
// @Router       /upload/image [delete]
func _() {}

