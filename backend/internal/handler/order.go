package handler

import (
	"fmt"
	"net/http"
	"time"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/service"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	orderRepo         *repository.OrderRepository
	productRepo       *repository.ProductRepository
	paymentService    service.PaymentServiceInterface
	exchangeService   service.ExchangeServiceInterface
	notificationService *service.NotificationService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(paymentService service.PaymentServiceInterface, exchangeService service.ExchangeServiceInterface, notificationService *service.NotificationService) *OrderHandler {
	return &OrderHandler{
		orderRepo:          repository.NewOrderRepository(),
		productRepo:        repository.NewProductRepository(),
		paymentService:     paymentService,
		exchangeService:    exchangeService,
		notificationService: notificationService,
	}
}

// CreateOrderRequest represents the request body for creating an order
type CreateOrderRequest struct {
	Items           []OrderItemRequest `json:"items" binding:"required"`
	ShippingAddress models.Address     `json:"shippingAddress" binding:"required"`
	BillingAddress  *models.Address    `json:"billingAddress"`
	PaymentMethod   string             `json:"paymentMethod" binding:"required"`
	PaymentCurrency string             `json:"paymentCurrency" binding:"required"`
}

type OrderItemRequest struct {
	ProductID string `json:"productId" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

// CreateOrder handles POST /api/orders
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	// Validate items and calculate totals
	var subtotal float64
	var orderItems []models.OrderItem

	for _, item := range req.Items {
		product, err := h.productRepo.GetByID(item.ProductID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusNotFound, fmt.Sprintf("Product %s not found", item.ProductID), "NOT_FOUND")
			return
		}

		if product.Stock < item.Quantity {
			utils.ErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Insufficient stock for product %s", product.Name), "INSUFFICIENT_STOCK")
			return
		}

		itemPrice := product.Price * float64(item.Quantity)
		subtotal += itemPrice

		orderItems = append(orderItems, models.OrderItem{
			ProductID: product.ID,
			Quantity:  item.Quantity,
			Price:     product.Price,
			Subtotal:  itemPrice,
		})
	}

	shipping := 10.00 // Fixed shipping cost
	total := subtotal + shipping

	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%s", uuid.New().String()[:8])

	// Create order
	order := &models.Order{
		OrderNumber:     orderNumber,
		UserID:          userIDStr,
		ShippingAddress: req.ShippingAddress,
		BillingAddress:  req.BillingAddress,
		Subtotal:        subtotal,
		Shipping:        shipping,
		Total:           total,
		PaymentMethod:   models.PaymentMethod(req.PaymentMethod),
		PaymentCurrency: req.PaymentCurrency,
		Status:          models.OrderStatusPending,
		Items:           orderItems,
	}

	// Create order with items in a transaction
	if err := h.orderRepo.CreateWithItems(order, orderItems); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, fmt.Sprintf("Failed to create order: %v", err), "INTERNAL_ERROR")
		return
	}

	// Generate payment address if crypto payment
	var paymentAddress *service.PaymentAddress
	if req.PaymentMethod == "crypto" {
		// Convert total to crypto
		cryptoPrices, err := h.exchangeService.ConvertToCrypto(total)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get exchange rates", "INTERNAL_ERROR")
			return
		}

		amount := cryptoPrices[req.PaymentCurrency]
		addr, err := h.paymentService.GeneratePaymentAddress(req.PaymentCurrency, amount, 60)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate payment address", "INTERNAL_ERROR")
			return
		}
		paymentAddress = addr

		// Create payment record
		paymentRepo := repository.NewPaymentRepository()
		payment := &models.Payment{
			OrderID:               order.ID,
			Address:               addr.Address,
			Amount:                amount,
			Currency:              req.PaymentCurrency,
			Status:                models.PaymentStatusPending,
			QRCode:                addr.QRCode,
			ExpiresAt:             addr.ExpiresAt,
			RequiredConfirmations: h.paymentService.GetRequiredConfirmations(req.PaymentCurrency),
		}
		paymentRepo.Create(payment)
	}

	// Reload order with relationships (including payment)
	order, _ = h.orderRepo.GetByID(order.ID)
	if order.Payment == nil && paymentAddress != nil {
		// Load payment if it was just created
		paymentRepo := repository.NewPaymentRepository()
		payment, _ := paymentRepo.GetByOrderID(order.ID)
		order.Payment = payment
	}

	response := gin.H{
		"order": order,
	}
	if paymentAddress != nil {
		response["paymentAddress"] = paymentAddress.Address
		response["paymentAmount"] = paymentAddress.Amount
		response["paymentQrCode"] = paymentAddress.QRCode
		response["expiresAt"] = paymentAddress.ExpiresAt.Format(time.RFC3339)
	}

	// Send order created notification
	if h.notificationService != nil {
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   userIDStr,
				Type:     models.NotificationTypeOrderCreated,
				Title:    "Order Created",
				Message:  fmt.Sprintf("Your order #%s has been created successfully", order.OrderNumber),
				Data:     models.NotificationData{"orderId": order.ID, "orderNumber": order.OrderNumber, "total": order.Total},
				Channels: []models.NotificationChannel{}, // Use all enabled channels
				Async:    true,
			})
		}()
	}

	// Set Location header for created resource
	location := fmt.Sprintf("/api/v1/orders/%s", order.ID)
	utils.CreatedResponse(c, response, location)
}

// ListOrders handles GET /api/v1/orders
func (h *OrderHandler) ListOrders(c *gin.Context) {
	userID, _ := c.Get("userID")
	userIDStr := userID.(string)

	page, limit := utils.GetPaginationParams(c)

	orders, total, err := h.orderRepo.GetByUserID(userIDStr, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"orders": orders,
		"total":  total,
	})
}

// GetOrder handles GET /api/orders/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	// Verify ownership
	if order.UserID != userID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, order)
}

// ConfirmPayment handles POST /api/orders/:id/confirm-payment
func (h *OrderHandler) ConfirmPayment(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	if order.UserID != userID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	var req struct {
		TransactionID string `json:"transactionId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	// Verify payment
	verified, _, err := h.paymentService.VerifyPayment(
		order.ID,
		order.PaymentCurrency,
		req.TransactionID,
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VERIFICATION_FAILED")
		return
	}

	// Update payment and order status
	if verified {
		order.Status = models.OrderStatusConfirmed
		h.orderRepo.Update(order)

		// Send order status changed notification
		if h.notificationService != nil {
			go func() {
				ctx := c.Request.Context()
				h.notificationService.Send(ctx, &service.SendRequest{
					UserID:   order.UserID,
					Type:     models.NotificationTypeOrderStatusChanged,
					Title:    "Order Confirmed",
					Message:  fmt.Sprintf("Your order #%s has been confirmed", order.OrderNumber),
					Data:     models.NotificationData{"orderId": order.ID, "orderNumber": order.OrderNumber, "status": string(order.Status)},
					Channels: []models.NotificationChannel{},
					Async:    true,
				})
			}()
		}
	}

	utils.SuccessResponse(c, http.StatusOK, order)
}

// CancelOrder handles POST /api/orders/:id/cancel
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	if order.UserID != userID.(string) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", "FORBIDDEN")
		return
	}

	if order.Status != models.OrderStatusPending {
		utils.ErrorResponse(c, http.StatusBadRequest, "Only pending orders can be cancelled", "BAD_REQUEST")
		return
	}

	order.Status = models.OrderStatusCancelled
	if err := h.orderRepo.Update(order); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to cancel order", "INTERNAL_ERROR")
		return
	}

	// Send order status changed notification
	if h.notificationService != nil {
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   order.UserID,
				Type:     models.NotificationTypeOrderStatusChanged,
				Title:    "Order Cancelled",
				Message:  fmt.Sprintf("Your order #%s has been cancelled", order.OrderNumber),
				Data:     models.NotificationData{"orderId": order.ID, "orderNumber": order.OrderNumber, "status": string(order.Status)},
				Channels: []models.NotificationChannel{},
				Async:    true,
			})
		}()
	}

	utils.SuccessResponse(c, http.StatusOK, order)
}
