package workers

import (
	"log"
	"time"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
)

// AuctionCloser is a background worker that closes auctions when they reach their end time
type AuctionCloser struct {
	auctionRepo *repository.AuctionRepository
	interval    time.Duration
}

func NewAuctionCloser(auctionRepo *repository.AuctionRepository) *AuctionCloser {
	return &AuctionCloser{
		auctionRepo: auctionRepo,
		interval:    10 * time.Second, // Check every 10 seconds
	}
}

func (w *AuctionCloser) Start() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for range ticker.C {
		w.processAuctions()
	}
}

func (w *AuctionCloser) processAuctions() {
	// Get all live auctions
	auctions, err := w.auctionRepo.GetLiveAuctions()
	if err != nil {
		log.Printf("Error fetching live auctions: %v", err)
		return
	}

	now := time.Now()
	for _, auction := range auctions {
		if now.After(auction.EndTime) {
			// Close the auction
			auction.Status = models.AuctionStatusClosed
			if err := w.auctionRepo.Update(&auction); err != nil {
				log.Printf("Error closing auction %d: %v", auction.ID, err)
			} else {
				log.Printf("Closed auction %d", auction.ID)
				// TODO: Trigger settlement process
			}
		}
	}
}

