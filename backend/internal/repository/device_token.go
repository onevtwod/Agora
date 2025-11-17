package repository

import (
	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// DeviceTokenRepository handles device token database operations
type DeviceTokenRepository struct {
	db *gorm.DB
}

// NewDeviceTokenRepository creates a new device token repository
func NewDeviceTokenRepository() *DeviceTokenRepository {
	return &DeviceTokenRepository{
		db: database.GetDB(),
	}
}

// NewDeviceTokenRepositoryWithDB creates a new device token repository with a specific database connection
func NewDeviceTokenRepositoryWithDB(db *gorm.DB) *DeviceTokenRepository {
	return &DeviceTokenRepository{
		db: db,
	}
}

// Create creates or updates a device token
func (r *DeviceTokenRepository) Create(deviceToken *models.DeviceToken) error {
	return r.db.Where("user_id = ? AND token = ?", deviceToken.UserID, deviceToken.Token).
		Assign(*deviceToken).
		FirstOrCreate(deviceToken).Error
}

// GetByUserID gets all device tokens for a user
func (r *DeviceTokenRepository) GetByUserID(userID string) ([]models.DeviceToken, error) {
	var tokens []models.DeviceToken
	err := r.db.Where("user_id = ?", userID).Find(&tokens).Error
	return tokens, err
}

// GetByID gets a device token by ID
func (r *DeviceTokenRepository) GetByID(id string) (*models.DeviceToken, error) {
	var deviceToken models.DeviceToken
	err := r.db.Where("id = ?", id).First(&deviceToken).Error
	if err != nil {
		return nil, err
	}
	return &deviceToken, nil
}

// GetByToken gets a device token by token string
func (r *DeviceTokenRepository) GetByToken(token string) (*models.DeviceToken, error) {
	var deviceToken models.DeviceToken
	err := r.db.Where("token = ?", token).First(&deviceToken).Error
	if err != nil {
		return nil, err
	}
	return &deviceToken, nil
}

// Delete deletes a device token by ID
func (r *DeviceTokenRepository) Delete(id string) error {
	return r.db.Delete(&models.DeviceToken{}, "id = ?", id).Error
}

// DeleteByToken deletes a device token by token string
func (r *DeviceTokenRepository) DeleteByToken(token string) error {
	return r.db.Delete(&models.DeviceToken{}, "token = ?", token).Error
}

// DeleteByUserID deletes all device tokens for a user
func (r *DeviceTokenRepository) DeleteByUserID(userID string) error {
	return r.db.Delete(&models.DeviceToken{}, "user_id = ?", userID).Error
}

