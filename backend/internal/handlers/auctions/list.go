package auctions

import (
	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func List(c *fiber.Ctx) error {
	status := c.Query("status", "live")
	
	auctionRepo := repository.NewAuctionRepository()
	
	var auctions []models.Auction
	var err error
	
	if status == "all" {
		// Get all auctions
		auctions, err = auctionRepo.GetByStatus(models.AuctionStatusLive)
		if err == nil {
			upcoming, _ := auctionRepo.GetByStatus(models.AuctionStatusUpcoming)
			closed, _ := auctionRepo.GetByStatus(models.AuctionStatusClosed)
			auctions = append(auctions, upcoming...)
			auctions = append(auctions, closed...)
		}
	} else {
		auctions, err = auctionRepo.GetByStatus(models.AuctionStatus(status))
	}
	
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(utils.InternalServerResponse("Failed to fetch auctions"))
	}

	return c.JSON(fiber.Map{
		"auctions": auctions,
		"count":    len(auctions),
	})
}

