package listing

import (
	"github.com/auctionproject/backend/internal/repository"
)

type Service struct {
	listingRepo *repository.ListingRepository
}

func NewService(listingRepo *repository.ListingRepository) *Service {
	return &Service{
		listingRepo: listingRepo,
	}
}

// TODO: Add listing business logic methods here
// - Validate listing data
// - Process image uploads
// - Handle listing status transitions

