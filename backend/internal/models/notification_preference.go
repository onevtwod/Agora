package models

import (
	"time"
)

// NotificationPreference represents user notification preferences
type NotificationPreference struct {
	ID        string             `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID    string             `gorm:"type:uuid;not null;index" json:"userId"`
	Channel   NotificationChannel `gorm:"type:varchar(20);not null" json:"channel"`
	EventType NotificationType   `gorm:"type:varchar(50);not null" json:"eventType"`
	Enabled   bool               `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (NotificationPreference) TableName() string {
	return "notification_preferences"
}

