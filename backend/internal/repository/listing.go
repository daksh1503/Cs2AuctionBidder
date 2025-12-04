package repository

import (
	"github.com/auctionproject/backend/internal/database"
	"github.com/auctionproject/backend/internal/models"
)

type ListingRepository struct {
	db interface {
		Create(value interface{}) *interface{}
		First(dest interface{}, conds ...interface{}) interface{}
		Where(query interface{}, args ...interface{}) interface{}
		Preload(query string, args ...interface{}) interface{}
	}
}

func NewListingRepository() *ListingRepository {
	return &ListingRepository{
		db: database.DB,
	}
}

func (r *ListingRepository) Create(listing *models.Listing) error {
	return database.DB.Create(listing).Error
}

func (r *ListingRepository) GetByID(id uint) (*models.Listing, error) {
	var listing models.Listing
	err := database.DB.Preload("Seller").First(&listing, id).Error
	if err != nil {
		return nil, err
	}
	return &listing, nil
}

func (r *ListingRepository) GetBySellerID(sellerID uint) ([]models.Listing, error) {
	var listings []models.Listing
	err := database.DB.Where("seller_id = ?", sellerID).
		Order("created_at DESC").
		Find(&listings).Error
	return listings, err
}

func (r *ListingRepository) Update(listing *models.Listing) error {
	return database.DB.Save(listing).Error
}

