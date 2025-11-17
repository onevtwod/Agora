package handler

// This file contains Swagger annotations for payment endpoints

// @Summary      Get payment address
// @Description  Get a cryptocurrency payment address for an order
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Param        orderId  path      string  true   "Order ID"
// @Param        currency query     string  true   "Cryptocurrency (btc, eth, usdt)"
// @Success      200      {object}  object
// @Failure      400      {object}  object
// @Failure      404      {object}  object
// @Router       /payments/{orderId}/address [get]
func _() {}

// @Summary      Verify payment
// @Description  Verify a cryptocurrency payment transaction
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Param        payment  body      object  true  "Payment verification request"
// @Success      200     {object}  object
// @Failure      400     {object}  object
// @Failure      404     {object}  object
// @Router       /payments/verify [post]
func _() {}

// @Summary      Get payment status
// @Description  Get the payment status for an order
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Param        orderId  path      string  true  "Order ID"
// @Success      200      {object}  object
// @Failure      404      {object}  object
// @Router       /payments/{orderId}/status [get]
func _() {}

// @Summary      Get supported currencies
// @Description  Get list of supported cryptocurrency currencies
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Success      200  {object}  object
// @Router       /payments/currencies [get]
func _() {}
