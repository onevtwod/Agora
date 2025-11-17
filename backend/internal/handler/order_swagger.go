package handler

// This file contains Swagger annotations for order endpoints

// @Summary      Create order
// @Description  Create a new order with items
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        order  body      CreateOrderRequest  true  "Order creation request"
// @Success      201    {object}  object
// @Failure      400    {object}  object
// @Failure      401    {object}  object
// @Failure      404    {object}  object
// @Router       /orders [post]
func _() {}

// @Summary      List user orders
// @Description  Get a paginated list of orders for the authenticated user
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int  false  "Page number" default(1)
// @Param        limit  query     int  false  "Items per page" default(10)
// @Success      200    {object}  object
// @Failure      401    {object}  object
// @Router       /orders [get]
func _() {}

// @Summary      Get order by ID
// @Description  Get detailed information about a specific order
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /orders/{id} [get]
func _() {}

// @Summary      Confirm payment
// @Description  Confirm payment for an order
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Order ID"
// @Param        body body      object  true  "Payment confirmation" schema(confirmPayment)
// @Success      200  {object}  object
// @Failure      400  {object}  object
// @Failure      401  {object}  object
// @Router       /orders/{id}/confirm-payment [post]
func _() {}

// @Summary      Cancel order
// @Description  Cancel a pending order
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  object
// @Failure      400  {object}  object
// @Failure      401  {object}  object
// @Router       /orders/{id}/cancel [post]
func _() {}

