package handler

// This file contains Swagger annotations for review endpoints

// @Summary      Create review
// @Description  Create a new product review
// @Tags         Reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        review  body      CreateReviewRequest  true  "Review creation request"
// @Success      201     {object}  object
// @Failure      400     {object}  object
// @Failure      401     {object}  object
// @Router       /reviews [post]
func _() {}

// @Summary      Update review
// @Description  Update an existing review
// @Tags         Reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string             true  "Review ID"
// @Param        review  body      CreateReviewRequest  true  "Review update request"
// @Success      200     {object}  object
// @Failure      400     {object}  object
// @Failure      401     {object}  object
// @Failure      403     {object}  object
// @Router       /reviews/{id} [put]
func _() {}

// @Summary      Delete review
// @Description  Delete a review
// @Tags         Reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Review ID"
// @Success      204  "No Content"
// @Failure      401  {object}  object
// @Failure      403  {object}  object
// @Router       /reviews/{id} [delete]
func _() {}

// @Summary      Get product reviews
// @Description  Get reviews for a specific product
// @Tags         Reviews
// @Accept       json
// @Produce      json
// @Param        id      path      string  true   "Product ID"
// @Param        page    query     int     false  "Page number" default(1)
// @Param        limit   query     int     false  "Items per page" default(10)
// @Success      200     {object}  object
// @Router       /products/{id}/reviews [get]
func _() {}

// @Summary      Get user reviews
// @Description  Get all reviews by the authenticated user
// @Tags         Reviews
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  object
// @Failure      401  {object}  object
// @Router       /reviews/me [get]
func _() {}
