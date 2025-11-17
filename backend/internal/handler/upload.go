package handler

import (
	"net/http"

	"agora/backend/internal/service"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// UploadHandler handles file upload requests
type UploadHandler struct {
	uploadService *service.UploadService
}

// NewUploadHandler creates a new upload handler
func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// UploadImage handles POST /api/upload/image
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "File is required", "BAD_REQUEST")
		return
	}

	// Validate image
	maxSize := int64(5 * 1024 * 1024) // 5MB
	if err := h.uploadService.ValidateImage(file, maxSize); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	result, err := h.uploadService.UploadImage(file)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload image", "INTERNAL_ERROR")
		return
	}

	utils.CreatedResponse(c, result, "")
}

// UploadImages handles POST /api/upload/images
func (h *UploadHandler) UploadImages(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid form data", "BAD_REQUEST")
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Files are required", "BAD_REQUEST")
		return
	}

	// Validate all images
	maxSize := int64(5 * 1024 * 1024) // 5MB
	for _, file := range files {
		if err := h.uploadService.ValidateImage(file, maxSize); err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
			return
		}
	}

	results, err := h.uploadService.UploadImages(files)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload images", "INTERNAL_ERROR")
		return
	}

	utils.CreatedResponse(c, results, "")
}

// DeleteImage handles DELETE /api/upload/image
func (h *UploadHandler) DeleteImage(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "URL is required", "BAD_REQUEST")
		return
	}

	if err := h.uploadService.DeleteImage(url); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete image", "INTERNAL_ERROR")
		return
	}

	c.Status(http.StatusNoContent)
}
