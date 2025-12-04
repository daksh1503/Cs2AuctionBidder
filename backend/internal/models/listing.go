package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Listing struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	SellerID      uint           `gorm:"not null;index" json:"seller_id"`
	Seller        User           `gorm:"foreignKey:SellerID" json:"seller,omitempty"`
	SkinMetadata  json.RawMessage `gorm:"type:jsonb" json:"skin_metadata"`
	Images        json.RawMessage `gorm:"type:jsonb" json:"images"` // Array of image URLs
	ReservePrice  int64          `gorm:"default:0" json:"reserve_price"` // In tokens
	Status        string         `gorm:"type:varchar(20);default:'draft'" json:"status"` // draft, active, sold, cancelled
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

