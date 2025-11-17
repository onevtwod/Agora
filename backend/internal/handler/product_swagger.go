package handler

// This file contains Swagger annotations for product endpoints

// @Summary      List products
// @Description  Get a paginated list of products with optional filters
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        page        query     int     false  "Page number" default(1)
// @Param        limit       query     int     false  "Items per page" default(12)
// @Param        category    query     string  false  "Category ID"
// @Param        search      query     string  false  "Search query"
// @Param        minPrice    query     number  false  "Minimum price"
// @Param        maxPrice    query     number  false  "Maximum price"
// @Param        inStock     query     bool    false  "Filter by stock availability"
// @Param        rating      query     number  false  "Minimum rating"
// @Param        sort        query     string  false  "Sort option: newest, oldest, price-asc, price-desc, name-asc, name-desc, rating-desc, popular"
// @Success      200         {object}  object
// @Failure      400         {object}  object
// @Failure      500         {object}  object
// @Router       /products [get]
func _() {}

// @Summary      Get product by ID
// @Description  Get detailed information about a specific product
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  object
// @Failure      404  {object}  object
// @Router       /products/{id} [get]
func _() {}

// @Summary      Get featured products
// @Description  Get a list of featured products
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Number of products" default(8)
// @Success      200    {object}  object
// @Router       /products/featured [get]
func _() {}

// @Summary      Get new arrivals
// @Description  Get a list of newly added products
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Number of products" default(8)
// @Success      200    {object}  object
// @Router       /products/new-arrivals [get]
func _() {}

// @Summary      Get bestsellers
// @Description  Get a list of bestseller products
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        limit  query     int  false  "Number of products" default(8)
// @Success      200    {object}  object
// @Router       /products/bestsellers [get]
func _() {}

// @Summary      Search products
// @Description  Search products by query string
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        q      query     string  true   "Search query"
// @Param        page   query     int     false  "Page number" default(1)
// @Param        limit  query     int     false  "Items per page" default(12)
// @Success      200    {object}  object
// @Failure      400    {object}  object
// @Router       /products/search [get]
func _() {}

