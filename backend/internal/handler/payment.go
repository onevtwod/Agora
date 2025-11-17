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

// PaymentHandler handles payment-related HTTP requests
type PaymentHandler struct {
	orderRepo          *repository.OrderRepository
	paymentService     *service.PaymentService
	exchangeService    *service.ExchangeService
	notificationService *service.NotificationService
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentService *service.PaymentService, exchangeService *service.ExchangeService, notificationService *service.NotificationService) *PaymentHandler {
	return &PaymentHandler{
		orderRepo:          repository.NewOrderRepository(),
		paymentService:     paymentService,
		exchangeService:    exchangeService,
		notificationService: notificationService,
	}
}

// GetPaymentAddress handles GET /api/payments/:orderId/address
func (h *PaymentHandler) GetPaymentAddress(c *gin.Context) {
	orderID := c.Param("orderId")
	currency := c.Query("currency")
	if currency == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Currency is required", "BAD_REQUEST")
		return
	}

	order, err := h.orderRepo.GetByID(orderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	// Convert total to crypto
	cryptoPrices, err := h.exchangeService.ConvertToCrypto(order.Total)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get exchange rates", "INTERNAL_ERROR")
		return
	}

	amount := cryptoPrices[currency]
	address, err := h.paymentService.GeneratePaymentAddress(currency, amount, 60)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate payment address", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, address)
}

// VerifyPayment handles POST /api/payments/verify
func (h *PaymentHandler) VerifyPayment(c *gin.Context) {
	var req struct {
		OrderID       string `json:"orderId" binding:"required"`
		TransactionID string `json:"transactionId" binding:"required"`
		Currency      string `json:"currency" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		return
	}

	order, err := h.orderRepo.GetByID(req.OrderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	verified, confirmations, err := h.paymentService.VerifyPayment(
		order.ID,
		req.Currency,
		req.TransactionID,
	)

	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VERIFICATION_FAILED")
		return
	}

	requiredConfirmations := h.paymentService.GetRequiredConfirmations(req.Currency)

	// Send payment confirmed notification if verified
	if verified && h.notificationService != nil {
		go func() {
			ctx := c.Request.Context()
			h.notificationService.Send(ctx, &service.SendRequest{
				UserID:   order.UserID,
				Type:     models.NotificationTypePaymentConfirmed,
				Title:    "Payment Confirmed",
				Message:  fmt.Sprintf("Your payment for order #%s has been confirmed", order.OrderNumber),
				Data:     models.NotificationData{"orderId": order.ID, "orderNumber": order.OrderNumber, "transactionId": req.TransactionID, "currency": req.Currency},
				Channels: []models.NotificationChannel{},
				Async:    true,
			})
		}()
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"verified":              verified,
		"confirmed":             verified,
		"confirmations":         confirmations,
		"requiredConfirmations": requiredConfirmations,
	})
}

// GetPaymentStatus handles GET /api/payments/:orderId/status
func (h *PaymentHandler) GetPaymentStatus(c *gin.Context) {
	orderID := c.Param("orderId")

	order, err := h.orderRepo.GetByID(orderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", "NOT_FOUND")
		return
	}

	if order.Payment == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Payment not found", "NOT_FOUND")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"status":                order.Payment.Status,
		"confirmations":         order.Payment.Confirmations,
		"requiredConfirmations": order.Payment.RequiredConfirmations,
		"transactionId":         order.Payment.TransactionID,
	})
}

// GetCurrencies handles GET /api/payments/currencies
func (h *PaymentHandler) GetCurrencies(c *gin.Context) {
	currencies := h.paymentService.GetSupportedCurrencies()
	utils.SuccessResponse(c, http.StatusOK, currencies)
}
