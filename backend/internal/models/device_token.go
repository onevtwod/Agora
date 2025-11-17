package models

import (
	"time"
)

// DevicePlatform represents the device platform
type DevicePlatform string

const (
	DevicePlatformIOS     DevicePlatform = "ios"
	DevicePlatformAndroid DevicePlatform = "android"
)

// DeviceToken represents a device token for push notifications
type DeviceToken struct {
	ID        string        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID    string        `gorm:"type:uuid;not null;index" json:"userId"`
	Token     string        `gorm:"type:varchar(500);not null;index" json:"token"`
	Platform  DevicePlatform `gorm:"type:varchar(20);not null;index" json:"platform"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (DeviceToken) TableName() string {
	return "device_tokens"
}

