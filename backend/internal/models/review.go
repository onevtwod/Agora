package models

import (
	"time"

	"gorm.io/gorm"
)

// Review represents a product review
type Review struct {
	ID              string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ProductID       string    `gorm:"type:uuid;not null;index" json:"productId"`
	UserID          string    `gorm:"type:uuid;not null;index" json:"userId"`
	Rating          int       `gorm:"not null;check:rating >= 1 AND rating <= 5" json:"rating"`
	Title           string    `gorm:"type:varchar(255)" json:"title"`
	Comment         string    `gorm:"type:text" json:"comment"`
	VerifiedPurchase bool     `gorm:"default:false" json:"verifiedPurchase"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Product Product `gorm:"foreignKey:ProductID" json:"-"`
	User    User    `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (Review) TableName() string {
	return "reviews"
}

