package handler

// This file contains Swagger annotations for category endpoints

// @Summary      List categories
// @Description  Get a list of all product categories
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Success      200  {object}  object
// @Failure      500  {object}  object
// @Router       /categories [get]
func _() {}

// @Summary      Get category by slug
// @Description  Get detailed information about a specific category
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        slug  path      string  true  "Category slug"
// @Success      200   {object}  object
// @Failure      404   {object}  object
// @Router       /categories/{slug} [get]
func _() {}

// @Summary      Get category products
// @Description  Get a paginated list of products in a specific category
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        slug      path      string  false  "Category slug"
// @Param        page      query     int     false  "Page number" default(1)
// @Param        limit     query     int     false  "Items per page" default(12)
// @Param        search    query     string  false  "Search query"
// @Param        minPrice  query     number  false  "Minimum price"
// @Param        maxPrice  query     number  false  "Maximum price"
// @Success      200       {object}  object
// @Failure      404       {object}  object
// @Router       /categories/{slug}/products [get]
func _() {}
