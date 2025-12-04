package repository

import (
	"github.com/auctionproject/backend/internal/database"
	"github.com/auctionproject/backend/internal/models"
	"gorm.io/gorm"
)

type BidRepository struct {
	db *gorm.DB
}

func NewBidRepository() *BidRepository {
	return &BidRepository{
		db: database.DB,
	}
}

func (r *BidRepository) Create(bid *models.Bid) error {
	return r.db.Create(bid).Error
}

func (r *BidRepository) GetByAuctionID(auctionID uint) ([]models.Bid, error) {
	var bids []models.Bid
	err := r.db.Where("auction_id = ? AND is_valid = ?", auctionID, true).
		Preload("Bidder").
		Order("amount_tokens DESC, created_at ASC").
		Find(&bids).Error
	return bids, err
}

func (r *BidRepository) GetHighestBid(auctionID uint) (*models.Bid, error) {
	var bid models.Bid
	err := r.db.Where("auction_id = ? AND is_valid = ?", auctionID, true).
		Preload("Bidder").
		Order("amount_tokens DESC, created_at ASC").
		First(&bid).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bid, nil
}

func (r *BidRepository) GetByBidderID(bidderID uint) ([]models.Bid, error) {
	var bids []models.Bid
	err := r.db.Where("bidder_id = ?", bidderID).
		Preload("Auction").
		Order("created_at DESC").
		Find(&bids).Error
	return bids, err
}

