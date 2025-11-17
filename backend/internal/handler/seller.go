package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/service"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// SellerHandler handles seller-related HTTP requests
type SellerHandler struct {
	productRepo         *repository.ProductRepository
	orderRepo           *repository.OrderRepository
	notificationService *service.NotificationService
}

// NewSellerHandler creates a new seller handler
func NewSellerHandler(notificationService *service.NotificationService) *SellerHandler {
	return &SellerHandler{
		productRepo:         repository.NewProductRepository(),
		orderRepo:           repository.NewOrderRepository(),
		notificationService: notificationService,
	}
}

// ListSellerProducts handles GET /api/seller/products
func (h *SellerHandler) ListSellerProducts(c *gin.Context) {
	sellerID, _ := c.Get("userID")
	sellerIDStr := sellerID.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	products, total, err := h.productRepo.GetBySellerID(sellerIDStr, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"products": products,
		"total":    total,
	})
}

// GetSellerProduct handles GET /api/seller/products/:id
func (h *SellerHandler) GetSellerProduct(c *gin.Context) {
	id := c.Param("id")
	sellerID, _ := c.Get("userID")

	product, err := h.productRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", "NOT_FOUND")
		return
	}

	if product.SellerID != sellerID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, product)
}

// CreateSellerProduct handles POST /api/seller/products
func (h *SellerHandler) CreateSellerProduct(c *gin.Context) {
	sellerID, _ := c.Get("userID")
	sellerIDStr := sellerID.(string)

	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	product.SellerID = sellerIDStr
	if err := h.productRepo.Create(&product); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, product)
}

// UpdateSellerProduct handles PUT /api/seller/products/:id
func (h *SellerHandler) UpdateSellerProduct(c *gin.Context) {
	id := c.Param("id")
	sellerID, _ := c.Get("userID")

	product, err := h.productRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", "NOT_FOUND")
		return
	}

	if product.SellerID != sellerID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := c.ShouldBindJSON(&product); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	if err := h.productRepo.Update(product); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update product", "INTERNAL_ERROR")
		return
	}

	// Send product updated notification
	if h.notificationService != nil {
		sellerID, _ := c.Get("userID")
		sellerIDStr := sellerID.(string)
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   sellerIDStr,
				Type:     models.NotificationTypeProductUpdated,
				Title:    "Product Updated",
				Message:  fmt.Sprintf("Your product '%s' has been updated", product.Name),
				Data:     models.NotificationData{"productId": product.ID, "productName": product.Name},
				Channels: []models.NotificationChannel{},
				Async:    true,
			})

			// Check for low stock and send alert
			if product.Stock > 0 && product.Stock <= 10 {
				go func() {
					h.notificationService.Send(ctx, &service.SendRequest{
						UserID:   sellerIDStr,
						Type:     models.NotificationTypeLowStock,
						Title:    "Low Stock Alert",
						Message:  fmt.Sprintf("Your product '%s' is running low on stock (%d remaining)", product.Name, product.Stock),
						Data:     models.NotificationData{"productId": product.ID, "productName": product.Name, "stock": product.Stock},
						Channels: []models.NotificationChannel{},
						Async:    true,
					})
				}()
			}
		}()
	}

	utils.SuccessResponse(c, http.StatusOK, product)
}

// DeleteSellerProduct handles DELETE /api/seller/products/:id
func (h *SellerHandler) DeleteSellerProduct(c *gin.Context) {
	id := c.Param("id")
	sellerID, _ := c.Get("userID")

	product, err := h.productRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", "NOT_FOUND")
		return
	}

	if product.SellerID != sellerID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if err := h.productRepo.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete product", "INTERNAL_ERROR")
		return
	}

	c.Status(http.StatusNoContent)
}

// ListSellerOrders handles GET /api/seller/orders
func (h *SellerHandler) ListSellerOrders(c *gin.Context) {
	sellerID, _ := c.Get("userID")
	sellerIDStr := sellerID.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	orders, total, err := h.orderRepo.GetBySellerID(sellerIDStr, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"orders": orders,
		"total":  total,
	})
}

// GetSellerOrder handles GET /api/seller/orders/:id
func (h *SellerHandler) GetSellerOrder(c *gin.Context) {
	id := c.Param("id")
	sellerID, _ := c.Get("userID")

	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	// Verify order contains seller's products
	hasSellerProduct := false
	for _, item := range order.Items {
		if item.Product.SellerID == sellerID.(string) {
			hasSellerProduct = true
			break
		}
	}

	if !hasSellerProduct {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, order)
}

// UpdateOrderStatus handles PUT /api/seller/orders/:id/status
func (h *SellerHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	sellerID, _ := c.Get("userID")

	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	// Verify order contains seller's products
	hasSellerProduct := false
	for _, item := range order.Items {
		if item.Product.SellerID == sellerID.(string) {
			hasSellerProduct = true
			break
		}
	}

	if !hasSellerProduct {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	var req struct {
		Status         string `json:"status" binding:"required"`
		TrackingNumber string `json:"trackingNumber"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	if err := h.orderRepo.UpdateStatus(id, models.OrderStatus(req.Status), req.TrackingNumber); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update order status", "INTERNAL_ERROR")
		return
	}

	order, _ = h.orderRepo.GetByID(id)

	// Send order status changed notification to buyer
	if h.notificationService != nil {
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   order.UserID,
				Type:     models.NotificationTypeOrderStatusChanged,
				Title:    "Order Status Updated",
				Message:  fmt.Sprintf("Your order #%s status has been updated to %s", order.OrderNumber, req.Status),
				Data:     models.NotificationData{"orderId": order.ID, "orderNumber": order.OrderNumber, "status": req.Status, "trackingNumber": req.TrackingNumber},
				Channels: []models.NotificationChannel{},
				Async:    true,
			})
		}()
	}

	utils.SuccessResponse(c, http.StatusOK, order)
}

// GetSellerStats handles GET /api/seller/stats
func (h *SellerHandler) GetSellerStats(c *gin.Context) {
	sellerID, _ := c.Get("userID")
	sellerIDStr := sellerID.(string)
	period := c.DefaultQuery("period", "month")

	// Get seller's products
	products, _, _ := h.productRepo.GetBySellerID(sellerIDStr, 1, 1000)

	// Calculate stats
	var totalSales, totalOrders, totalProducts int
	var revenue float64

	for _, product := range products {
		totalProducts++
		totalSales += product.Sales
		revenue += product.Revenue
	}

	orders, _, _ := h.orderRepo.GetBySellerID(sellerIDStr, 1, 1000)
	totalOrders = len(orders)

	// Calculate crypto revenue (simplified)
	revenueCrypto := gin.H{
		"btc":  revenue / 50000, // Example rate
		"eth":  revenue / 3000,
		"usdt": revenue,
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"totalSales":    totalSales,
		"totalOrders":   totalOrders,
		"totalProducts": totalProducts,
		"revenue":       revenue,
		"revenueCrypto": revenueCrypto,
		"period":        period,
	})
}
