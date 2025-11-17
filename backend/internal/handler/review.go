package handler

import (
	"fmt"
	"net/http"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/service"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ReviewHandler handles review-related HTTP requests
type ReviewHandler struct {
	reviewRepo          *repository.ReviewRepository
	productRepo         *repository.ProductRepository
	notificationService *service.NotificationService
}

// NewReviewHandler creates a new review handler
func NewReviewHandler(notificationService *service.NotificationService) *ReviewHandler {
	return &ReviewHandler{
		reviewRepo:          repository.NewReviewRepository(),
		productRepo:         repository.NewProductRepository(),
		notificationService: notificationService,
	}
}

// CreateReviewRequest represents the request body for creating a review
type CreateReviewRequest struct {
	ProductID string `json:"productId" binding:"required"`
	Rating    int    `json:"rating" binding:"required,min=1,max=5"`
	Title     string `json:"title"`
	Comment   string `json:"comment"`
	OrderID   string `json:"orderId"`
}

// CreateReview handles POST /api/reviews
func (h *ReviewHandler) CreateReview(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	// Verify product exists
	_, err := h.productRepo.GetByID(req.ProductID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", "NOT_FOUND")
		return
	}

	// Sanitize user input
	review := &models.Review{
		ProductID:        req.ProductID,
		UserID:           userIDStr,
		Rating:           req.Rating,
		Title:            utils.SanitizeString(req.Title),
		Comment:          utils.SanitizeHTML(req.Comment),
		VerifiedPurchase: req.OrderID != "",
	}

	if err := h.reviewRepo.Create(review); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create review", "INTERNAL_ERROR")
		return
	}

	// Update product rating
	avgRating, _ := h.reviewRepo.GetAverageRating(req.ProductID)
	product, _ := h.productRepo.GetByID(req.ProductID)
	product.Rating = avgRating
	product.ReviewCount++
	h.productRepo.Update(product)

	// Send review received notification to seller
	if h.notificationService != nil && product.SellerID != "" {
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   product.SellerID,
				Type:     models.NotificationTypeReviewReceived,
				Title:    "New Review Received",
				Message:  fmt.Sprintf("Your product '%s' received a new %d-star review", product.Name, review.Rating),
				Data:     models.NotificationData{"productId": product.ID, "productName": product.Name, "reviewId": review.ID, "rating": review.Rating},
				Channels: []models.NotificationChannel{},
				Async:    true,
			})
		}()
	}

	location := fmt.Sprintf("/api/v1/reviews/%s", review.ID)
	utils.CreatedResponse(c, review, location)
}

// UpdateReview handles PUT /api/reviews/:id
func (h *ReviewHandler) UpdateReview(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	review, err := h.reviewRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Review not found", "NOT_FOUND")
		return
	}

	if review.UserID != userID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	if req.Rating > 0 {
		review.Rating = req.Rating
	}
	if req.Title != "" {
		review.Title = utils.SanitizeString(req.Title)
	}
	if req.Comment != "" {
		review.Comment = utils.SanitizeHTML(req.Comment)
	}

	if err := h.reviewRepo.Update(review); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update review", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, review)
}

// DeleteReview handles DELETE /api/reviews/:id
func (h *ReviewHandler) DeleteReview(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	review, err := h.reviewRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Review not found", "NOT_FOUND")
		return
	}

	if review.UserID != userID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := h.reviewRepo.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete review", "INTERNAL_ERROR")
		return
	}

	utils.NoContentResponse(c)
}

// GetProductReviews handles GET /api/v1/products/:id/reviews
func (h *ReviewHandler) GetProductReviews(c *gin.Context) {
	productID := c.Param("id")
	page, limit := utils.GetPaginationParams(c)

	reviews, total, err := h.reviewRepo.GetByProductID(productID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch reviews", "INTERNAL_ERROR")
		return
	}

	avgRating, _ := h.reviewRepo.GetAverageRating(productID)

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"reviews":       reviews,
		"total":         total,
		"averageRating": avgRating,
	})
}

// GetMyReviews handles GET /api/reviews/me
func (h *ReviewHandler) GetMyReviews(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	reviews, err := h.reviewRepo.GetByUserID(userIDStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch reviews", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, reviews)
}
