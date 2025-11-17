package handler

import (
	"net/http"
	"strconv"

	"agora/backend/internal/models"
	"agora/backend/internal/repository"
	"agora/backend/internal/service"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles product-related HTTP requests
type ProductHandler struct {
	productRepo     *repository.ProductRepository
	exchangeService service.ExchangeServiceInterface
}

// NewProductHandler creates a new product handler
func NewProductHandler(exchangeService service.ExchangeServiceInterface) *ProductHandler {
	return &ProductHandler{
		productRepo:     repository.NewProductRepository(),
		exchangeService: exchangeService,
	}
}

// ListProducts handles GET /api/v1/products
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
func (h *ProductHandler) ListProducts(c *gin.Context) {
	page, limit := utils.GetPaginationParams(c)

	filters := make(map[string]interface{})

	if category := utils.GetStringQuery(c, "category", ""); category != "" {
		filters["category_id"] = category
	}
	if search := utils.GetStringQuery(c, "search", ""); search != "" {
		filters["search"] = search
	}
	if minPrice := utils.GetFloatQuery(c, "minPrice", 0); minPrice > 0 {
		filters["min_price"] = minPrice
	}
	if maxPrice := utils.GetFloatQuery(c, "maxPrice", 0); maxPrice > 0 {
		filters["max_price"] = maxPrice
	}
	if utils.GetBoolQuery(c, "inStock") {
		filters["in_stock"] = true
	}
	if rating := utils.GetFloatQuery(c, "rating", 0); rating > 0 {
		filters["rating"] = rating
	}
	if sort := utils.GetStringQuery(c, "sort", ""); sort != "" {
		filters["sort"] = sort
	}

	products, total, err := h.productRepo.List(page, limit, filters)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", "INTERNAL_ERROR")
		return
	}

	// Update crypto prices
	for i := range products {
		if cryptoPrices, err := h.exchangeService.ConvertToCrypto(products[i].Price); err == nil {
			products[i].PriceCrypto = models.PriceCrypto{
				BTC:  cryptoPrices["BTC"],
				ETH:  cryptoPrices["ETH"],
				USDT: cryptoPrices["USDT"],
			}
		}
	}

	pagination := &utils.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      int(total),
		TotalPages: utils.CalculateTotalPages(int(total), limit),
	}

	utils.PaginatedResponse(c, products, pagination)
}

// GetProduct handles GET /api/products/:id
// @Summary      Get product by ID
// @Description  Get detailed information about a specific product
// @Tags         Products
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Product ID"
// @Success      200  {object}  object
// @Failure      404  {object}  object
// @Router       /products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")

	product, err := h.productRepo.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Product not found", "NOT_FOUND")
		return
	}

	// Update crypto prices
	if cryptoPrices, err := h.exchangeService.ConvertToCrypto(product.Price); err == nil {
		product.PriceCrypto = models.PriceCrypto{
			BTC:  cryptoPrices["BTC"],
			ETH:  cryptoPrices["ETH"],
			USDT: cryptoPrices["USDT"],
		}
	}

	// Increment views (async, don't wait for completion)
	go h.productRepo.IncrementViews(id)

	// Set cache headers (ETag could be added based on product updated_at)
	c.Header("Cache-Control", "public, max-age=300") // Cache for 5 minutes
	utils.SuccessResponse(c, http.StatusOK, product)
}

// GetFeatured handles GET /api/products/featured
func (h *ProductHandler) GetFeatured(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))

	products, err := h.productRepo.GetFeatured(limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch featured products", "INTERNAL_ERROR")
		return
	}

	// Update crypto prices
	for i := range products {
		if cryptoPrices, err := h.exchangeService.ConvertToCrypto(products[i].Price); err == nil {
			products[i].PriceCrypto = models.PriceCrypto{
				BTC:  cryptoPrices["BTC"],
				ETH:  cryptoPrices["ETH"],
				USDT: cryptoPrices["USDT"],
			}
		}
	}

	utils.SuccessResponse(c, http.StatusOK, products)
}

// GetNewArrivals handles GET /api/products/new-arrivals
func (h *ProductHandler) GetNewArrivals(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))

	products, err := h.productRepo.GetNewArrivals(limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch new arrivals", "INTERNAL_ERROR")
		return
	}

	// Update crypto prices
	for i := range products {
		if cryptoPrices, err := h.exchangeService.ConvertToCrypto(products[i].Price); err == nil {
			products[i].PriceCrypto = models.PriceCrypto{
				BTC:  cryptoPrices["BTC"],
				ETH:  cryptoPrices["ETH"],
				USDT: cryptoPrices["USDT"],
			}
		}
	}

	utils.SuccessResponse(c, http.StatusOK, products)
}

// GetBestsellers handles GET /api/products/bestsellers
func (h *ProductHandler) GetBestsellers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "8"))

	products, err := h.productRepo.GetBestsellers(limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch bestsellers", "INTERNAL_ERROR")
		return
	}

	// Update crypto prices
	for i := range products {
		if cryptoPrices, err := h.exchangeService.ConvertToCrypto(products[i].Price); err == nil {
			products[i].PriceCrypto = models.PriceCrypto{
				BTC:  cryptoPrices["BTC"],
				ETH:  cryptoPrices["ETH"],
				USDT: cryptoPrices["USDT"],
			}
		}
	}

	utils.SuccessResponse(c, http.StatusOK, products)
}

// SearchProducts handles GET /api/products/search
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	// Same as ListProducts but with required q parameter
	q := c.Query("q")
	if q == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Search query is required", "BAD_REQUEST")
		return
	}

	// Use ListProducts logic with search filter
	h.ListProducts(c)
}
