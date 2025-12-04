package auctions

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/redis"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type BidRequest struct {
	Amount int64 `json:"amount" validate:"required,min=1"`
}

func Bid(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	auctionID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid auction ID"))
	}

	var req BidRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	auctionRepo := repository.NewAuctionRepository()
	auction, err := auctionRepo.GetByID(uint(auctionID))
	if err != nil {
		return c.Status(404).JSON(utils.NotFoundResponse("Auction not found"))
	}

	// Validate auction is live
	if auction.Status != models.AuctionStatusLive {
		return c.Status(400).JSON(utils.BadRequestResponse("Auction is not live"))
	}

	// TODO: Add more validation (check user balance, minimum increment, etc.)
	// This is a placeholder - full implementation would use Redis LUA script

	bid := &models.Bid{
		AuctionID:    uint(auctionID),
		BidderID:     userID,
		AmountTokens: req.Amount,
		IsValid:      true,
	}

	bidRepo := repository.NewBidRepository()
	if err := bidRepo.Create(bid); err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to place bid"))
	}

	// Publish bid event to Redis
	event := redis.BidEvent{
		AuctionID: uint(auctionID),
		BidderID:  userID,
		Amount:    req.Amount,
		Timestamp: time.Now().Unix(),
	}
	_ = redis.PublishBidEvent(event)

	return c.JSON(fiber.Map{
		"message": "Bid placed successfully",
		"bid":     bid,
	})
}

