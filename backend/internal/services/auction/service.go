package auction

import (
	"time"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
)

type Service struct {
	auctionRepo *repository.AuctionRepository
	bidRepo     *repository.BidRepository
}

func NewService(auctionRepo *repository.AuctionRepository, bidRepo *repository.BidRepository) *Service {
	return &Service{
		auctionRepo: auctionRepo,
		bidRepo:     bidRepo,
	}
}

func (s *Service) ValidateBid(auctionID uint, bidAmount int64) error {
	auction, err := s.auctionRepo.GetByID(auctionID)
	if err != nil {
		return err
	}

	// Check if auction is live
	if auction.Status != models.AuctionStatusLive {
		return ErrAuctionNotLive
	}

	// Check if auction has ended
	if time.Now().After(auction.EndTime) {
		return ErrAuctionClosed
	}

	// Get current highest bid
	highestBid, err := s.bidRepo.GetHighestBid(auctionID)
	if err != nil {
		return err
	}

	// Validate bid amount
	if highestBid != nil {
		if bidAmount <= highestBid.AmountTokens {
			return ErrBidTooLow
		}
		if (bidAmount - highestBid.AmountTokens) < auction.MinIncrement {
			return ErrIncrementTooSmall
		}
	} else {
		// First bid must be at least reserve price
		if bidAmount < auction.ReservePrice {
			return ErrBidBelowReserve
		}
	}

	return nil
}

var (
	ErrAuctionNotLive   = &AuctionError{Message: "Auction is not live"}
	ErrAuctionClosed    = &AuctionError{Message: "Auction has closed"}
	ErrBidTooLow        = &AuctionError{Message: "Bid amount is too low"}
	ErrIncrementTooSmall = &AuctionError{Message: "Bid increment is too small"}
	ErrBidBelowReserve  = &AuctionError{Message: "Bid is below reserve price"}
)

type AuctionError struct {
	Message string
}

func (e *AuctionError) Error() string {
	return e.Message
}

