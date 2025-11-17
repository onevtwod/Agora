package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// PriceCrypto represents cryptocurrency prices
type PriceCrypto struct {
	BTC  float64 `json:"btc"`
	ETH  float64 `json:"eth"`
	USDT float64 `json:"usdt"`
}

// Value implements the driver.Valuer interface
func (p PriceCrypto) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// Scan implements the sql.Scanner interface
func (p *PriceCrypto) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, p)
}

// Specifications represents product specifications as JSON
type Specifications map[string]interface{}

// Value implements the driver.Valuer interface
func (s Specifications) Value() (driver.Value, error) {
	return json.Marshal(s)
}

// Scan implements the sql.Scanner interface
func (s *Specifications) Scan(value interface{}) error {
	if value == nil {
		*s = make(Specifications)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}

// Product represents a product in the system
type Product struct {
	ID               string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name             string         `gorm:"not null" json:"name"`
	Description      string         `gorm:"type:text" json:"description"`
	ShortDescription string         `gorm:"type:text" json:"shortDescription"`
	Price            float64        `gorm:"not null" json:"price"`
	PriceCrypto      PriceCrypto    `gorm:"type:jsonb" json:"priceCrypto"`
	Images           StringArray    `gorm:"type:text[]" json:"images"`
	CategoryID       string         `gorm:"type:uuid;not null;index" json:"-"`
	SellerID         string         `gorm:"type:uuid;not null;index" json:"-"`
	Stock            int            `gorm:"default:0" json:"stock"`
	SKU              string         `gorm:"uniqueIndex" json:"sku"`
	Rating           float64        `gorm:"default:0" json:"rating"`
	ReviewCount      int            `gorm:"default:0" json:"reviewCount"`
	Specifications   Specifications `gorm:"type:jsonb" json:"specifications"`
	Tags             StringArray    `gorm:"type:text[]" json:"tags"`
	Views            int            `gorm:"default:0" json:"views,omitempty"`
	Sales            int            `gorm:"default:0" json:"sales,omitempty"`
	Revenue          float64        `gorm:"default:0" json:"revenue,omitempty"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Category   Category    `gorm:"foreignKey:CategoryID" json:"category"`
	Seller     User        `gorm:"foreignKey:SellerID" json:"seller"`
	Reviews    []Review    `gorm:"foreignKey:ProductID" json:"-"`
	OrderItems []OrderItem `gorm:"foreignKey:ProductID" json:"-"`
}

// TableName specifies the table name
func (Product) TableName() string {
	return "products"
}
