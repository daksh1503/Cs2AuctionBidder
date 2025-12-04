package workers

import (
	"log"

	"github.com/auctionproject/backend/internal/repository"
)

// SettlementWorker processes auction settlements after auctions close
type SettlementWorker struct {
	auctionRepo *repository.AuctionRepository
	bidRepo     *repository.BidRepository
	userRepo    *repository.UserRepository
}

func NewSettlementWorker(
	auctionRepo *repository.AuctionRepository,
	bidRepo *repository.BidRepository,
	userRepo *repository.UserRepository,
) *SettlementWorker {
	return &SettlementWorker{
		auctionRepo: auctionRepo,
		bidRepo:     bidRepo,
		userRepo:    userRepo,
	}
}

func (w *SettlementWorker) SettleAuction(auctionID uint) error {
	// Get auction
	auction, err := w.auctionRepo.GetByID(auctionID)
	if err != nil {
		return err
	}

	// Get highest bid
	highestBid, err := w.bidRepo.GetHighestBid(auctionID)
	if err != nil {
		return err
	}

	if highestBid == nil {
		log.Printf("No bids for auction %d, marking as closed", auctionID)
		return nil
	}

	// TODO: Implement settlement logic
	// 1. Deduct tokens from winner
	// 2. Refund tokens to other bidders
	// 3. Transfer item ownership
	// 4. Create transaction records
	// 5. Send notifications

	log.Printf("Settling auction %d: winner is bidder %d with bid %d", 
		auctionID, highestBid.BidderID, highestBid.AmountTokens)

	return nil
}

