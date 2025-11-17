package repository

import (
	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// ReviewRepository handles review database operations
type ReviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository creates a new review repository
func NewReviewRepository() *ReviewRepository {
	return &ReviewRepository{
		db: database.GetDB(),
	}
}

// Create creates a new review
func (r *ReviewRepository) Create(review *models.Review) error {
	return r.db.Create(review).Error
}

// GetByID gets a review by ID
func (r *ReviewRepository) GetByID(id string) (*models.Review, error) {
	var review models.Review
	err := r.db.Preload("User").Preload("Product").
		Where("id = ?", id).First(&review).Error
	return &review, err
}

// GetByProductID gets reviews for a product
func (r *ReviewRepository) GetByProductID(productID string, page, limit int) ([]models.Review, int64, error) {
	var reviews []models.Review
	var total int64

	query := r.db.Model(&models.Review{}).Where("product_id = ?", productID).Preload("User")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error

	return reviews, total, err
}

// GetByUserID gets reviews by user ID
func (r *ReviewRepository) GetByUserID(userID string) ([]models.Review, error) {
	var reviews []models.Review
	err := r.db.Preload("Product").Where("user_id = ?", userID).Find(&reviews).Error
	return reviews, err
}

// GetAverageRating gets the average rating for a product
func (r *ReviewRepository) GetAverageRating(productID string) (float64, error) {
	var avg float64
	err := r.db.Model(&models.Review{}).
		Where("product_id = ?", productID).
		Select("COALESCE(AVG(rating), 0)").
		Scan(&avg).Error
	return avg, err
}

// Update updates a review
func (r *ReviewRepository) Update(review *models.Review) error {
	return r.db.Save(review).Error
}

// Delete deletes a review
func (r *ReviewRepository) Delete(id string) error {
	return r.db.Delete(&models.Review{}, "id = ?", id).Error
}
