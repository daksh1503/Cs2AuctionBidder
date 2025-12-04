package models

import (
	"time"

	"gorm.io/gorm"
)

type AuctionStatus string

const (
	AuctionStatusUpcoming AuctionStatus = "upcoming"
	AuctionStatusLive     AuctionStatus = "live"
	AuctionStatusClosed   AuctionStatus = "closed"
	AuctionStatusCancelled AuctionStatus = "cancelled"
)

type Auction struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	ListingID    uint          `gorm:"not null;index" json:"listing_id"`
	Listing      Listing       `gorm:"foreignKey:ListingID" json:"listing,omitempty"`
	StartTime    time.Time     `gorm:"not null;index" json:"start_time"`
	EndTime      time.Time     `gorm:"not null;index" json:"end_time"`
	ReservePrice int64         `gorm:"default:0" json:"reserve_price"` // In tokens
	Status       AuctionStatus `gorm:"type:varchar(20);default:'upcoming'" json:"status"`
	MinIncrement int64         `gorm:"default:1" json:"min_increment"` // Minimum bid increment in tokens
	SoftCloseExtension int     `gorm:"default:120" json:"soft_close_extension"` // Seconds to extend if bid in last 30s
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

