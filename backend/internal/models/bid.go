package models

import (
	"time"

	"gorm.io/gorm"
)

type Bid struct {
	ID        uint          `gorm:"primaryKey" json:"id"`
	AuctionID uint          `gorm:"not null;index" json:"auction_id"`
	Auction   Auction       `gorm:"foreignKey:AuctionID" json:"auction,omitempty"`
	BidderID  uint          `gorm:"not null;index" json:"bidder_id"`
	Bidder    User          `gorm:"foreignKey:BidderID" json:"bidder,omitempty"`
	AmountTokens int64      `gorm:"not null" json:"amount_tokens"`
	IsValid   bool          `gorm:"default:true" json:"is_valid"`
	CreatedAt time.Time     `gorm:"index" json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

