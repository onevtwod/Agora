package handler

// This file contains Swagger annotations for seller endpoints

// @Summary      List seller products
// @Description  Get a paginated list of products for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int     false  "Page number" default(1)
// @Param        limit  query     int     false  "Items per page" default(20)
// @Success      200    {object}  object
// @Failure      401    {object}  object
// @Failure      403    {object}  object
// @Router       /seller/products [get]
func _() {}

// @Summary      Get seller product
// @Description  Get detailed information about a specific seller product
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /seller/products/{id} [get]
func _() {}

// @Summary      Create seller product
// @Description  Create a new product for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        product  body      object  true  "Product creation request"
// @Success      201      {object}  object
// @Failure      400      {object}  object
// @Failure      401      {object}  object
// @Failure      403      {object}  object
// @Router       /seller/products [post]
func _() {}

// @Summary      Update seller product
// @Description  Update an existing product for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string  true  "Product ID"
// @Param        product  body      object  true  "Product update request"
// @Success      200      {object}  object
// @Failure      400      {object}  object
// @Failure      401      {object}  object
// @Failure      403      {object}  object
// @Failure      404      {object}  object
// @Router       /seller/products/{id} [put]
func _() {}

// @Summary      Delete seller product
// @Description  Delete a product for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product ID"
// @Success      204  "No Content"
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /seller/products/{id} [delete]
func _() {}

// @Summary      List seller orders
// @Description  Get a paginated list of orders for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int     false  "Page number" default(1)
// @Param        limit  query     int     false  "Items per page" default(20)
// @Success      200    {object}  object
// @Failure      401    {object}  object
// @Failure      403    {object}  object
// @Router       /seller/orders [get]
func _() {}

// @Summary      Get seller order
// @Description  Get detailed information about a specific seller order
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Order ID"
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Failure      404  {object}  object
// @Router       /seller/orders/{id} [get]
func _() {}

// @Summary      Update order status
// @Description  Update the status of an order for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      string  true  "Order ID"
// @Param        status body      object  true  "Order status update request"
// @Success      200    {object}  object
// @Failure      400    {object}  object
// @Failure      401    {object}  object
// @Failure      403    {object}  object
// @Failure      404    {object}  object
// @Router       /seller/orders/{id}/status [put]
func _() {}

// @Summary      Get seller stats
// @Description  Get statistics for the authenticated seller
// @Tags         Seller
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        period query     string  false  "Time period (day, week, month, year)" default(month)
// @Success      200    {object}  object
// @Failure      401    {object}  object
// @Failure      403    {object}  object
// @Router       /seller/stats [get]
func _() {}

