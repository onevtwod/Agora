package handler

import (
	"net/http"
	"strconv"

	"agora/backend/internal/repository"
	"agora/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// CategoryHandler handles category-related HTTP requests
type CategoryHandler struct {
	categoryRepo *repository.CategoryRepository
	productRepo  *repository.ProductRepository
}

// NewCategoryHandler creates a new category handler
func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{
		categoryRepo: repository.NewCategoryRepository(),
		productRepo:  repository.NewProductRepository(),
	}
}

// ListCategories handles GET /api/categories
func (h *CategoryHandler) ListCategories(c *gin.Context) {
	categories, err := h.categoryRepo.List()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch categories", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, categories)
}

// GetCategory handles GET /api/categories/:slug
func (h *CategoryHandler) GetCategory(c *gin.Context) {
	slug := c.Param("slug")

	category, err := h.categoryRepo.GetBySlug(slug)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found", "NOT_FOUND")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, category)
}

// GetCategoryProducts handles GET /api/categories/:slug/products
func (h *CategoryHandler) GetCategoryProducts(c *gin.Context) {
	slug := c.Param("slug")

	category, err := h.categoryRepo.GetBySlug(slug)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Category not found", "NOT_FOUND")
		return
	}

	// Get products with filters (similar to product list)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	filters := make(map[string]interface{})
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}
	if minPrice := c.Query("minPrice"); minPrice != "" {
		if val, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filters["min_price"] = val
		}
	}
	if maxPrice := c.Query("maxPrice"); maxPrice != "" {
		if val, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filters["max_price"] = val
		}
	}

	products, total, err := h.categoryRepo.GetProducts(category.ID, page, limit, filters)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch products", "INTERNAL_ERROR")
		return
	}

	pagination := &utils.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      int(total),
		TotalPages: utils.CalculateTotalPages(int(total), limit),
	}

	utils.PaginatedResponse(c, products, pagination)
}
