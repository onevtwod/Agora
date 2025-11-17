package repository

import (
	"agora/backend/internal/database"
	"agora/backend/internal/models"

	"gorm.io/gorm"
)

// NotificationPreferenceRepository handles notification preference database operations
type NotificationPreferenceRepository struct {
	db *gorm.DB
}

// NewNotificationPreferenceRepository creates a new notification preference repository
func NewNotificationPreferenceRepository() *NotificationPreferenceRepository {
	return &NotificationPreferenceRepository{
		db: database.GetDB(),
	}
}

// NewNotificationPreferenceRepositoryWithDB creates a new notification preference repository with a specific database connection
func NewNotificationPreferenceRepositoryWithDB(db *gorm.DB) *NotificationPreferenceRepository {
	return &NotificationPreferenceRepository{
		db: db,
	}
}

// GetPreferences gets all preferences for a user
func (r *NotificationPreferenceRepository) GetPreferences(userID string) ([]models.NotificationPreference, error) {
	var preferences []models.NotificationPreference
	err := r.db.Where("user_id = ?", userID).Find(&preferences).Error
	return preferences, err
}

// GetPreference gets a specific preference
func (r *NotificationPreferenceRepository) GetPreference(userID string, channel models.NotificationChannel, eventType models.NotificationType) (*models.NotificationPreference, error) {
	var preference models.NotificationPreference
	err := r.db.Where("user_id = ? AND channel = ? AND event_type = ?", userID, channel, eventType).
		First(&preference).Error
	if err != nil {
		return nil, err
	}
	return &preference, nil
}

// UpdatePreference updates or creates a preference
func (r *NotificationPreferenceRepository) UpdatePreference(preference *models.NotificationPreference) error {
	return r.db.Where("user_id = ? AND channel = ? AND event_type = ?",
		preference.UserID, preference.Channel, preference.EventType).
		Assign(*preference).
		FirstOrCreate(preference).Error
}

// SetDefaults sets default preferences for a user (all enabled)
func (r *NotificationPreferenceRepository) SetDefaults(userID string) error {
	channels := []models.NotificationChannel{
		models.NotificationChannelPush,
		models.NotificationChannelEmail,
		models.NotificationChannelSMS,
		models.NotificationChannelInApp,
	}

	eventTypes := []models.NotificationType{
		models.NotificationTypeOrderCreated,
		models.NotificationTypeOrderStatusChanged,
		models.NotificationTypePaymentConfirmed,
		models.NotificationTypeReviewReceived,
		models.NotificationTypeProductUpdated,
		models.NotificationTypeLowStock,
		models.NotificationTypePromotional,
	}

	for _, channel := range channels {
		for _, eventType := range eventTypes {
			preference := &models.NotificationPreference{
				UserID:    userID,
				Channel:   channel,
				EventType: eventType,
				Enabled:   true,
			}
			if err := r.UpdatePreference(preference); err != nil {
				return err
			}
		}
	}

	return nil
}

// IsEnabled checks if a specific preference is enabled
func (r *NotificationPreferenceRepository) IsEnabled(userID string, channel models.NotificationChannel, eventType models.NotificationType) (bool, error) {
	preference, err := r.GetPreference(userID, channel, eventType)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Default to enabled if preference doesn't exist
			return true, nil
		}
		return false, err
	}
	return preference.Enabled, nil
}

