package repository

import (
	"github.com/auctionproject/backend/internal/database"
	"github.com/auctionproject/backend/internal/models"
	"gorm.io/gorm"
)

type AuctionRepository struct {
	db *gorm.DB
}

func NewAuctionRepository() *AuctionRepository {
	return &AuctionRepository{
		db: database.DB,
	}
}

func (r *AuctionRepository) Create(auction *models.Auction) error {
	return r.db.Create(auction).Error
}

func (r *AuctionRepository) GetByID(id uint) (*models.Auction, error) {
	var auction models.Auction
	err := r.db.Preload("Listing").First(&auction, id).Error
	if err != nil {
		return nil, err
	}
	return &auction, nil
}

func (r *AuctionRepository) GetByStatus(status models.AuctionStatus) ([]models.Auction, error) {
	var auctions []models.Auction
	err := r.db.Where("status = ?", status).
		Preload("Listing").
		Order("start_time ASC").
		Find(&auctions).Error
	return auctions, err
}

func (r *AuctionRepository) Update(auction *models.Auction) error {
	return r.db.Save(auction).Error
}

func (r *AuctionRepository) GetLiveAuctions() ([]models.Auction, error) {
	var auctions []models.Auction
	err := r.db.Where("status = ?", models.AuctionStatusLive).
		Preload("Listing").
		Find(&auctions).Error
	return auctions, err
}

