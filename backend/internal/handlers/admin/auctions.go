package admin

import (
	"strconv"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type CreateAuctionRequest struct {
	ListingID    uint   `json:"listing_id" validate:"required"`
	StartTime    string `json:"start_time" validate:"required"`
	EndTime      string `json:"end_time" validate:"required"`
	ReservePrice int64  `json:"reserve_price"`
	MinIncrement int64  `json:"min_increment"`
}

func CreateAuction(c *fiber.Ctx) error {
	var req CreateAuctionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	// TODO: Parse start_time and end_time
	// This is a placeholder
	auction := &models.Auction{
		ListingID:    req.ListingID,
		ReservePrice: req.ReservePrice,
		MinIncrement: req.MinIncrement,
		Status:       models.AuctionStatusUpcoming,
	}

	auctionRepo := repository.NewAuctionRepository()
	if err := auctionRepo.Create(auction); err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to create auction"))
	}

	return c.Status(201).JSON(auction)
}

func UpdateAuctionStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid auction ID"))
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	auctionRepo := repository.NewAuctionRepository()
	auction, err := auctionRepo.GetByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(utils.NotFoundResponse("Auction not found"))
	}

	auction.Status = models.AuctionStatus(req.Status)
	if err := auctionRepo.Update(auction); err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to update auction"))
	}

	return c.JSON(auction)
}

